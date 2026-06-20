package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

// sql — workbench de consulta (somente leitura) sobre as conexões.
//   moc sql conns
//   moc sql tables <conn>
//   moc sql run <conn> "<sql>" [--limit N] [--json]

var sqlLimit int

var sqlCmd = &cobra.Command{
	Use:   "sql",
	Short: "Consulta SQL (somente leitura) nas conexões",
	RunE:  func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var sqlConnsCmd = &cobra.Command{
	Use:   "conns",
	Short: "Lista conexões consultáveis",
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiGet("/api/sql/connections", nil)
		if err != nil {
			return err
		}
		if status >= 400 {
			return apiErr(status, b)
		}
		var r struct {
			Connections []struct{ ID, Type string } `json:"connections"`
		}
		_ = json.Unmarshal(b, &r)
		for _, c := range r.Connections {
			fmt.Printf("%s (%s)\n", c.ID, c.Type)
		}
		return nil
	},
}

var sqlTablesCmd = &cobra.Command{
	Use:   "tables <conn>",
	Short: "Lista tabelas de uma conexão",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiGet("/api/sql/"+args[0]+"/tables", nil)
		if err != nil {
			return err
		}
		if status >= 400 {
			return apiErr(status, b)
		}
		var r struct {
			Tables []struct{ Full string } `json:"tables"`
		}
		_ = json.Unmarshal(b, &r)
		for _, t := range r.Tables {
			fmt.Println(t.Full)
		}
		return nil
	},
}

var sqlRunCmd = &cobra.Command{
	Use:   "run <conn> <sql>",
	Short: "Executa uma query (somente leitura)",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiSend("POST", "/api/sql/"+args[0]+"/query",
			map[string]any{"sql": args[1], "limit": sqlLimit})
		if err != nil {
			return err
		}
		if status >= 400 {
			return apiErr(status, b)
		}
		if jsonOutput {
			printJSON(b)
			return nil
		}
		printResult(b)
		return nil
	},
}

func init() {
	sqlRunCmd.Flags().IntVar(&sqlLimit, "limit", 500, "Máximo de linhas")
	sqlRunCmd.Flags().BoolVar(&jsonOutput, "json", false, "JSON output")
	sqlCmd.AddCommand(sqlConnsCmd, sqlTablesCmd, sqlRunCmd)
	rootCmd.AddCommand(sqlCmd)
}
