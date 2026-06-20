package cmd

import (
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// cube — camada semântica (OLAP) da plataforma.
//   moc cube ls
//   moc cube query <id> --dim a,b --measure x,y --filter k=v --drill geo:2 \
//                       --grain dia:month --compare yoy:receita [--json]
//   moc cube scaffold <conn> "<sql>" --name "Nome"
//   moc cube precompute <id> --to <conn> --table <t> [--dataset <id>]

var (
	cubeDims    string
	cubeMeas    string
	cubeFilters []string
	cubeDrill   string
	cubeGrains  []string
	cubeCompare string

	scafName string

	pcTo, pcTable, pcKey, pcMode, pcDataset string
)

var cubeCmd = &cobra.Command{
	Use:   "cube",
	Short: "Cubos OLAP (consultar, criar de query, precomputar)",
	RunE:  func(cmd *cobra.Command, args []string) error { return cmd.Help() },
}

var cubeLsCmd = &cobra.Command{
	Use:     "ls",
	Aliases: []string{"list"},
	Short:   "Lista cubos do catálogo",
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiGet("/api/config/cube", nil)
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

// csv divide "a,b,c" em lista, ignorando vazios.
func csv(s string) []string {
	out := []string{}
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// scalar tenta int, senão string (para valores de filtro).
func scalar(s string) any {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return s
}

func cubeQueryBody() map[string]any {
	body := map[string]any{}
	if d := csv(cubeDims); len(d) > 0 {
		body["dimensions"] = d
	}
	if m := csv(cubeMeas); len(m) > 0 {
		body["measures"] = m
	}
	if len(cubeFilters) > 0 {
		f := map[string]any{}
		for _, kv := range cubeFilters {
			if i := strings.Index(kv, "="); i > 0 {
				f[kv[:i]] = scalar(kv[i+1:])
			}
		}
		body["filters"] = f
	}
	if cubeDrill != "" {
		if i := strings.Index(cubeDrill, ":"); i > 0 {
			depth, _ := strconv.Atoi(cubeDrill[i+1:])
			body["drill"] = map[string]any{"hierarchy": cubeDrill[:i], "depth": depth}
		}
	}
	if len(cubeGrains) > 0 {
		g := map[string]any{}
		for _, dg := range cubeGrains {
			if i := strings.Index(dg, ":"); i > 0 {
				g[dg[:i]] = dg[i+1:]
			}
		}
		body["time_grain"] = g
	}
	if cubeCompare != "" {
		if i := strings.Index(cubeCompare, ":"); i > 0 {
			body["compare"] = map[string]any{"kind": cubeCompare[:i], "measures": csv(cubeCompare[i+1:])}
		}
	}
	return body
}

var cubeQueryCmd = &cobra.Command{
	Use:   "query <id>",
	Short: "Executa um cubo",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiSend("POST", "/api/cube/"+args[0]+"/query", cubeQueryBody())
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

var cubeScaffoldCmd = &cobra.Command{
	Use:   "scaffold <conn> <sql>",
	Short: "Cria um rascunho de dataset+cube a partir de uma query",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		b, status, err := apiSend("POST", "/api/cube/scaffold-from-query",
			map[string]any{"connection_id": args[0], "sql": args[1], "name": scafName})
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

var cubePrecomputeCmd = &cobra.Command{
	Use:   "precompute <id>",
	Short: "Executa o cubo e grava o resultado num sink (datamart)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target := map[string]any{}
		if pcTable != "" {
			target["table"] = pcTable
		}
		if pcKey != "" {
			target["key"] = pcKey
		}
		body := cubeQueryBody()
		body["target_connection_id"] = pcTo
		body["target"] = target
		body["mode"] = pcMode
		if pcDataset != "" {
			body["dataset_id"] = pcDataset
		}
		b, status, err := apiSend("POST", "/api/cube/"+args[0]+"/precompute", body)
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
	cubeQueryCmd.Flags().StringVar(&cubeDims, "dim", "", "Dimensões (a,b)")
	cubeQueryCmd.Flags().StringVar(&cubeMeas, "measure", "", "Medidas (x,y)")
	cubeQueryCmd.Flags().StringArrayVar(&cubeFilters, "filter", nil, "Filtro k=v (repetível)")
	cubeQueryCmd.Flags().StringVar(&cubeDrill, "drill", "", "Drill hierarquia:profundidade")
	cubeQueryCmd.Flags().StringArrayVar(&cubeGrains, "grain", nil, "Grain dim:grão (repetível)")
	cubeQueryCmd.Flags().StringVar(&cubeCompare, "compare", "", "Período kind:medidas (yoy:receita)")
	cubeQueryCmd.Flags().BoolVar(&jsonOutput, "json", false, "JSON output")

	cubeScaffoldCmd.Flags().StringVar(&scafName, "name", "Novo cubo", "Nome do cubo")

	cubePrecomputeCmd.Flags().StringVar(&pcTo, "to", "", "Conexão destino (sink)")
	cubePrecomputeCmd.Flags().StringVar(&pcTable, "table", "", "Tabela destino (DuckDB)")
	cubePrecomputeCmd.Flags().StringVar(&pcKey, "key", "", "Objeto destino .parquet (S3)")
	cubePrecomputeCmd.Flags().StringVar(&pcMode, "mode", "replace", "replace|append")
	cubePrecomputeCmd.Flags().StringVar(&pcDataset, "dataset", "", "Registrar dataset com este id")
	cubePrecomputeCmd.Flags().StringVar(&cubeDims, "dim", "", "Dimensões (a,b)")
	cubePrecomputeCmd.Flags().StringVar(&cubeMeas, "measure", "", "Medidas (x,y)")

	cubeCmd.AddCommand(cubeLsCmd, cubeQueryCmd, cubeScaffoldCmd, cubePrecomputeCmd)
	rootCmd.AddCommand(cubeCmd)
}
