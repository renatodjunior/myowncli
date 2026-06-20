package cmd

import (
	"strings"

	"github.com/spf13/cobra"
)

// api — escape-hatch genérico: chama qualquer endpoint da API (estilo `aws`).
//   moc api GET /api/connectors
//   moc api POST /api/cube/vendas/query '{"dimensions":["regiao"]}'

var apiCmd = &cobra.Command{
	Use:   "api <MÉTODO> <path> [json-body]",
	Short: "Chama um endpoint qualquer da API MyOwnCube",
	Args:  cobra.RangeArgs(2, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		method := strings.ToUpper(args[0])
		path := args[1]
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		var body any
		if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
			body = rawJSON(args[2])
		}
		var (
			b      []byte
			status int
			err    error
		)
		if method == "GET" && body == nil {
			b, status, err = apiGet(path, nil)
		} else {
			b, status, err = apiSend(method, path, body)
		}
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

// rawJSON embrulha uma string para ser enviada como JSON cru (json.RawMessage).
func rawJSON(s string) any {
	return jsonRaw(s)
}

type jsonRaw string

func (r jsonRaw) MarshalJSON() ([]byte, error) {
	if strings.TrimSpace(string(r)) == "" {
		return []byte("null"), nil
	}
	return []byte(r), nil
}

func init() {
	rootCmd.AddCommand(apiCmd)
}
