package contracts

import (
	"encoding/json"
	"net/url"
	"strconv"

	"github.com/amezianechayer/corren-cli/internal"
	"github.com/spf13/cobra"
)

type auditEvent struct {
	Seq         int    `json:"seq"`
	Event       string `json:"event"`
	Transition  string `json:"transition"`
	Decision    string `json:"decision"`
	StandardRef string `json:"standard_ref"`
	TxID        int64  `json:"tx_id"`
}

type auditResult struct {
	Events     []auditEvent `json:"events"`
	ChainValid *bool        `json:"chain_valid"`
}

func newAuditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "audit <id>",
		Short: "Show a contract's AAOIFI audit trail and verify its hash chain",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := internal.NewClient(cmd)
			if err != nil {
				return err
			}
			data, err := client.Get("/contracts/" + url.PathEscape(args[0]) + "/audit?verify=true")
			if err != nil {
				return err
			}
			if internal.OutputIsJSON(cmd) {
				return internal.PrintRawJSON(cmd, data)
			}
			var a auditResult
			_ = json.Unmarshal(data, &a)
			rows := make([][]string, 0, len(a.Events))
			for _, e := range a.Events {
				rows = append(rows, []string{strconv.Itoa(e.Seq), e.Event, e.Transition, e.Decision, e.StandardRef, strconv.FormatInt(e.TxID, 10)})
			}
			internal.Table(cmd, []string{"seq", "event", "transition", "decision", "standard_ref", "tx_id"}, rows)
			if a.ChainValid != nil {
				if *a.ChainValid {
					internal.Success(cmd, "audit chain is valid")
				} else {
					internal.Warn(cmd, "audit chain is INVALID")
				}
			}
			return nil
		},
	}
}
