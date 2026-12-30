package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"slices"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/homecloudhq/homecloud/cli/internal/client"
	"github.com/homecloudhq/homecloud/cli/internal/core"
	"github.com/homecloudhq/homecloud/cli/internal/mcp"
)

// mcpConfig is what `mcp setup` saves for `mcp`: the assistant's own IAM user
// and what it may do.
type mcpConfig struct {
	User            string     `json:"user"`
	AccessKeyID     string     `json:"access_key_id"`
	SecretAccessKey string     `json:"secret_access_key"`
	Access          mcp.Access `json:"access"`
}

func mcpConfigFile() string { return filepath.Join(core.DefaultDataDir(), "mcp.json") }

func loadMCPConfig() (mcpConfig, bool, error) {
	var c mcpConfig
	b, err := os.ReadFile(mcpConfigFile())
	if errors.Is(err, os.ErrNotExist) {
		return c, false, nil
	}
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	return c, err == nil, err
}

const (
	mcpTag    = "homecloud:mcp" // marks the user as created by `mcp setup`
	mcpPolicy = "homecloud-mcp" // its inline policy
)

// mcpPolicyDoc completes the managed policy the user has. It repeats the
// limits of the MCP server in IAM, so that they hold for the key itself.
func mcpPolicyDoc(a mcp.Access) map[string]any {
	st := []map[string]any{{"Effect": "Allow", "Resource": "*", "Action": []string{ // reads that ReadOnlyAccess leaves out
		"iam:SimulatePrincipalPolicy", "iam:Get*", "iam:List*", "logs:FilterLogEvents", "logs:StartQuery", "dynamodb:Query", "dynamodb:Scan",
		"cloudformation:ValidateTemplate", "states:ValidateStateMachineDefinition", "events:TestEventPattern", "route53:TestDNSAnswer"}}}
	// A role can have more rights than the user, and a backup holds everything.
	deny := []string{"homecloud:CreateBackup", "sts:AssumeRole"}
	if !a.Secrets {
		deny = append(deny, "secretsmanager:GetSecretValue", "kms:Decrypt", "kms:GenerateDataKey*", "s3:AdministerServiceCredentials", "ec2:CreateKeyPair", "iam:CreateAccessKey")
	}
	if !a.Deletes {
		deny = append(deny, "*:Delete*", "*:Terminate*", "*:Purge*", "*:Deregister*", "*:BatchWrite*", "*:ScheduleKeyDeletion", "ssm:SendCommand", "rds-data:*")
	}
	return map[string]any{"Version": "2012-10-17", "Statement": append(st, map[string]any{"Effect": "Deny", "Action": deny, "Resource": "*"})}
}

func accessFlags(c *cobra.Command, a *mcp.Access) {
	c.Flags().BoolVar(&a.Writes, "allow-writes", false, "let the assistant create and change resources")
	c.Flags().BoolVar(&a.Deletes, "allow-deletes", false, "also let it delete, and run commands and SQL (implies --allow-writes)")
	c.Flags().BoolVar(&a.Secrets, "allow-secrets", false, "let it read secret values and passwords")
}

func whoami(c *client.Client) (name string, root bool, err error) {
	var p struct {
		UserName string `json:"user_name"`
		Root     bool   `json:"root"`
	}
	err = c.Do("GET", "/api/v1/auth/whoami", nil, &p)
	return p.UserName, p.Root, err
}

func init() {
	var a mcp.Access
	c := &cobra.Command{
		Use:   "mcp",
		Short: "Run the MCP server, which lets AI assistants use HomeCloud",
		Long: `Runs a Model Context Protocol server on standard input and output. AI
assistants such as Claude, Cursor and VS Code start it themselves.

Set it up once, then add it to your assistant:

  homecloud mcp setup

It is read-only unless setup was given --allow-writes, --allow-deletes or
--allow-secrets, and its IAM user limits it in the same way.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if a.Deletes {
				a.Writes = true
			}
			cl, err := client.New()
			if err != nil {
				return err
			}
			// Standard output carries the protocol: notices go to standard error.
			saved, ok, err := loadMCPConfig()
			if err != nil {
				return fmt.Errorf("read %s: %w", mcpConfigFile(), err)
			}
			if ok && os.Getenv("HOMECLOUD_ACCESS_KEY_ID") == "" {
				cl.P.AccessKeyID, cl.P.SecretAccessKey = saved.AccessKeyID, saved.SecretAccessKey
				if a != (mcp.Access{}) && a != saved.Access {
					return errors.New("change what the assistant may do with `homecloud mcp setup`, which also updates its IAM user")
				}
				a = saved.Access
			} else {
				_, root, err := whoami(cl)
				if a != (mcp.Access{}) && (err != nil || root) {
					if err != nil {
						return err
					}
					return errors.New("the root key bypasses IAM: run `homecloud mcp setup` with these flags to give the assistant a user of its own")
				}
				if root {
					fmt.Fprintln(os.Stderr, "homecloud mcp: using the root key, read-only. Run `homecloud mcp setup` to give the assistant an IAM user of its own.")
				}
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer stop()
			err = mcp.New(cl, a, Version).Run(ctx, &sdk.StdioTransport{})
			if ctx.Err() != nil {
				return nil
			}
			return err
		},
	}
	accessFlags(c, &a)
	RootCmd.AddCommand(c)
	c.AddCommand(mcpSetupCmd(), &cobra.Command{
		Use: "remove", Short: "Delete the assistant's IAM user and key", Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			saved, ok, err := loadMCPConfig()
			if err != nil {
				return err
			}
			if !ok {
				return errors.New("nothing to remove: `homecloud mcp setup` has not run here")
			}
			cl, err := client.New()
			if err != nil {
				return err
			}
			var ae *client.APIError
			if err := cl.Do("DELETE", "/api/v1/iam/users/"+url.PathEscape(saved.User), nil, nil); err != nil && !(errors.As(err, &ae) && ae.Status == http.StatusNotFound) {
				return err
			}
			if err := os.Remove(mcpConfigFile()); err != nil {
				return err
			}
			fmt.Printf("Deleted the IAM user %s. Remove homecloud from your assistant's MCP servers too.\n", saved.User)
			return nil
		},
	})
}

func mcpSetupCmd() *cobra.Command {
	var (
		a        mcp.Access
		user     string
		policies []string
	)
	c := &cobra.Command{
		Use:   "setup",
		Short: "Give the assistant an IAM user and print how to connect it",
		Long: `Creates an IAM user for AI assistants, or updates it, and prints the settings
for your assistant. Run it again to change what the assistant may do: the flags
you leave out are turned off.`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			if a.Deletes {
				a.Writes = true
			}
			cl, err := client.New()
			if err != nil {
				return err
			}
			if err := setupMCP(cl, user, a, policies); err != nil {
				return err
			}
			may := "read, but not change anything"
			switch {
			case a.Deletes:
				may = "read, create, change and delete"
			case a.Writes:
				may = "read, create and change, but not delete"
			}
			if a.Secrets {
				may += ", and see secret values"
			}
			fmt.Printf("The assistant is the IAM user %s. It may %s.\nRestart the assistant if it is already connected.\n\n%s", user, may, mcpInstructions())
			return nil
		},
	}
	accessFlags(c, &a)
	c.Flags().StringVar(&user, "user", "mcp", "name of the IAM user")
	c.Flags().StringSliceVar(&policies, "policy", nil, "more managed policies to attach, e.g. IAMFullAccess")
	return c
}

// setupMCP creates or updates the assistant's user and saves its key.
func setupMCP(cl *client.Client, user string, a mcp.Access, policies []string) error {
	path := "/api/v1/iam/users/" + url.PathEscape(user)
	var u struct {
		Tags     map[string]string `json:"tags"`
		Policies []string          `json:"attached_policies"`
		Keys     []any             `json:"access_keys"`
	}
	var ae *client.APIError
	err := cl.Do("GET", path, nil, &u)
	switch {
	case errors.As(err, &ae) && ae.Status == http.StatusNotFound:
		if err := cl.Do("POST", "/api/v1/iam/users", map[string]any{"name": user, "tags": map[string]string{mcpTag: "true"}}, nil); err != nil {
			return err
		}
	case err != nil:
		return err
	case u.Tags[mcpTag] == "":
		return fmt.Errorf("the IAM user %s exists and was not created by this command: choose another name with --user", user)
	}
	// Keep a key that still works: a running assistant has it.
	conf, ok, err := loadMCPConfig()
	if err != nil {
		return fmt.Errorf("read %s: %w", mcpConfigFile(), err)
	}
	if ok {
		own := *cl
		own.P.AccessKeyID, own.P.SecretAccessKey = conf.AccessKeyID, conf.SecretAccessKey
		name, _, err := whoami(&own)
		if ok = err == nil; ok && name != user {
			return fmt.Errorf("this machine is set up with the IAM user %s: run `homecloud mcp remove` first, or pass --user %s", name, name)
		}
	}
	if !ok && len(u.Keys) > 0 {
		return fmt.Errorf("the IAM user %s already has a key, probably on another machine: choose another name with --user, or start over with `homecloud iam delete-user %s`", user, user)
	}
	// The denials come first, so the user never has more than it should.
	if err := cl.Do("PUT", path+"/inline-policies/"+mcpPolicy, mcpPolicyDoc(a), nil); err != nil {
		return err
	}
	want := append([]string{"ReadOnlyAccess"}, policies...)
	if a.Writes {
		want[0] = "PowerUserAccess"
	}
	for _, p := range u.Policies {
		if !slices.Contains(want, p) {
			if err := cl.Do("DELETE", path+"/policies/"+url.PathEscape(p), nil, nil); err != nil {
				return err
			}
		}
	}
	for _, p := range want {
		if !slices.Contains(u.Policies, p) {
			if err := cl.Do("POST", path+"/policies", map[string]string{"policy": p}, nil); err != nil {
				return err
			}
		}
	}

	if !ok {
		if err := cl.Do("POST", path+"/access-keys", nil, &conf); err != nil {
			return err
		}
	}
	conf.User, conf.Access = user, a
	b, err := json.MarshalIndent(conf, "", "  ")
	if err != nil {
		return err
	}
	tmp := mcpConfigFile() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, mcpConfigFile())
}

// mcpInstructions tells how to add the server to an assistant.
func mcpInstructions() string {
	bin, err := os.Executable()
	if err != nil {
		bin = "homecloud"
	}
	server := map[string]any{"command": bin, "args": []string{"mcp"}}
	line := fmt.Sprintf("%q mcp", bin)
	if os.Getenv("HOMECLOUD_IN_CONTAINER") == "1" {
		// The assistant runs on the host and reaches the binary through Docker.
		server = map[string]any{"command": "docker", "args": []string{"exec", "-i", "homecloud", "homecloud", "mcp"}}
		line = "docker exec -i homecloud homecloud mcp"
	} else if dir := os.Getenv("HOMECLOUD_DATA_DIR"); dir != "" {
		server["env"] = map[string]string{"HOMECLOUD_DATA_DIR": dir}
		line = fmt.Sprintf("env HOMECLOUD_DATA_DIR=%q %s", dir, line)
	}
	b, _ := json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"homecloud": server}}, "", "  ")
	return "Claude Code:\n\n  claude mcp add homecloud -- " + line + "\n\nClaude Desktop, Cursor and others, in their MCP settings file:\n\n" + string(b) + "\n"
}
