package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
)

// sources — fontes/conexões da plataforma (estilo `aws configure`/catálogo).
//   moc sources ls            conexões salvas
//   moc sources catalog       tipos de conector disponíveis
//   moc sources test <id>     testa uma conexão

var sourcesCmd = &cobra.Command{
	Use:     "sources",
	Aliases: []string{"src", "conn"},
	Short:   "Fontes e conexões da plataforma",
	RunE:    func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var sourcesLsCmd = &cobra.Command{
	Use:     "ls",
	Aliases: []string{"list"},
	Short:   "Lista conexões salvas",
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiGet("/api/connectors/connections", nil)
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
		var r struct {
			Connections []struct {
				ID, Type, Label, Environment string
			} `json:"connections"`
		}
		_ = json.Unmarshal(b, &r)
		fmt.Println(styleHeader.Render("id | tipo | rótulo | ambiente"))
		for _, c := range r.Connections {
			fmt.Printf("%s | %s | %s | %s\n", c.ID, c.Type, c.Label, c.Environment)
		}
		return nil
	},
}

var sourcesCatalogCmd = &cobra.Command{
	Use:   "catalog",
	Short: "Lista os tipos de conector disponíveis",
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiGet("/api/connectors", nil)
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
		var r struct {
			Connectors []struct {
				ID, Label, Category string
				Installed           bool
			} `json:"connectors"`
		}
		_ = json.Unmarshal(b, &r)
		fmt.Println(styleHeader.Render("id | rótulo | categoria | instalado"))
		for _, c := range r.Connectors {
			ok := "não"
			if c.Installed {
				ok = "sim"
			}
			fmt.Printf("%s | %s | %s | %s\n", c.ID, c.Label, c.Category, ok)
		}
		return nil
	},
}

var sourcesTestCmd = &cobra.Command{
	Use:   "test <id>",
	Short: "Testa uma conexão",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiSend("POST", "/api/connectors/connections/"+args[0]+"/test", nil)
		if err != nil {
			return err
		}
		if status >= 400 {
			return apiErr(status, b)
		}
		printJSON(b)
		return nil
	},
}

func init() {
	sourcesLsCmd.Flags().BoolVar(&jsonOutput, "json", false, "JSON output")
	sourcesCatalogCmd.Flags().BoolVar(&jsonOutput, "json", false, "JSON output")
	sourcesCmd.AddCommand(sourcesLsCmd, sourcesCatalogCmd, sourcesTestCmd)
	rootCmd.AddCommand(sourcesCmd)
}
