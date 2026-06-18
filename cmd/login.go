package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	var apiURL, apiKey string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate a profile with an API key (stored in ~/.corren/config.json)",
		Long: "Save an API URL + API key under a named profile and make it active.\n" +
			"Use --profile to name the profile (default: sandbox). Missing values are prompted.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString(internal.ProfileFlag)
			if name == "" {
				name = "sandbox"
			}

			cfg, err := internal.LoadConfig()
			if err != nil {
				return err
			}
			existing := cfg.Profiles[name]

			reader := bufio.NewReader(cmd.InOrStdin())
			if apiURL == "" {
				def := existing.APIURL
				if def == "" {
					def = os.Getenv("CORREN_API_URL")
				}
				apiURL = prompt(cmd, reader, fmt.Sprintf("API URL [%s]: ", def))
				if apiURL == "" {
					apiURL = def
				}
			}
			if apiURL == "" {
				return fmt.Errorf("an API URL is required (set CORREN_API_URL or pass --api-url)")
			}
			if apiKey == "" {
				apiKey = prompt(cmd, reader, "API key (leave empty to keep current): ")
				if apiKey == "" {
					apiKey = existing.APIKey
				}
			}

			if cfg.Profiles == nil {
				cfg.Profiles = map[string]internal.Profile{}
			}
			cfg.Profiles[name] = internal.Profile{APIURL: apiURL, APIKey: apiKey}
			cfg.ActiveProfile = name
			if err := internal.SaveConfig(cfg); err != nil {
				return err
			}
			dir, _ := internal.ConfigDir()
			internal.Success(cmd, "profile %q saved and made active (%s)", name, dir+"/config.json")
			return nil
		},
	}
	cmd.Flags().StringVar(&apiURL, "api-url", "", "API URL for the profile (defaults to CORREN_API_URL)")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key for the profile")
	return cmd
}

func prompt(cmd *cobra.Command, r *bufio.Reader, label string) string {
	fmt.Fprint(cmd.OutOrStdout(), label)
	line, _ := r.ReadString('\n')
	return strings.TrimSpace(line)
}
