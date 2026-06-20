package cmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Cliente HTTP fino da API do MyOwnCube (FastAPI). base_url + token vêm do viper
// (~/.moc.yaml) ou das flags persistentes --base-url/--token. O CLI não roda o
// motor de dados — só chama a API, no estilo `aws`.

func baseURL() string {
	u := viper.GetString("base_url")
	if u == "" {
		u = "http://localhost:8000"
	}
	return strings.TrimRight(u, "/")
}

func httpClient() *http.Client { return &http.Client{Timeout: 60 * time.Second} }

func setAuth(req *http.Request) {
	if t := viper.GetString("token"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
}

// apiGet faz GET em path (já com /api/...) com query opcional, devolve corpo + status.
func apiGet(path string, q url.Values) ([]byte, int, error) {
	u := baseURL() + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, 0, err
	}
	setAuth(req)
	return do(req)
}

// apiSend faz METHOD em path com body JSON (nil = sem corpo).
func apiSend(method, path string, body any) ([]byte, int, error) {
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, baseURL()+path, rdr)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	setAuth(req)
	return do(req)
}

func do(req *http.Request) ([]byte, int, error) {
	resp, err := httpClient().Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("falha de conexão com %s (%s)", baseURL(), err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return b, resp.StatusCode, nil
}

// apiErr extrai a mensagem de erro (detail) do corpo da API, se houver.
func apiErr(status int, body []byte) error {
	var e struct {
		Detail any `json:"detail"`
	}
	if json.Unmarshal(body, &e) == nil && e.Detail != nil {
		if s, ok := e.Detail.(string); ok {
			return fmt.Errorf("HTTP %d: %s", status, s)
		}
		d, _ := json.Marshal(e.Detail)
		return fmt.Errorf("HTTP %d: %s", status, string(d))
	}
	return fmt.Errorf("HTTP %d: %s", status, strings.TrimSpace(string(body)))
}

// printJSON imprime um corpo JSON indentado.
func printJSON(body []byte) {
	var v any
	if json.Unmarshal(body, &v) == nil {
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(b))
		return
	}
	fmt.Println(string(body))
}

// printResult imprime um resultado {columns, data} como tabela simples.
func printResult(body []byte) {
	var r struct {
		Columns   []string `json:"columns"`
		Data      [][]any  `json:"data"`
		RowCount  int      `json:"row_count"`
		Truncated bool     `json:"truncated"`
	}
	if err := json.Unmarshal(body, &r); err != nil || r.Columns == nil {
		printJSON(body)
		return
	}
	fmt.Println(styleHeader.Render(strings.Join(r.Columns, " | ")))
	for _, row := range r.Data {
		cells := make([]string, len(row))
		for i, c := range row {
			if c == nil {
				cells[i] = styleDim.Render("NULL")
			} else {
				cells[i] = fmt.Sprintf("%v", c)
			}
		}
		fmt.Println(strings.Join(cells, " | "))
	}
	meta := fmt.Sprintf("%d linha(s)", r.RowCount)
	if r.Truncated {
		meta += " (truncado)"
	}
	fmt.Println(styleDim.Render(meta))
}
