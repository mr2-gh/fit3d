package exporter

import (
	"encoding/json"
	"fit3d/internal/analyzer"
)

// ExportToJSON は解析済みのデータをフロントエンドが受け取れるJSONバイトスライスに変換します。
func ExportToJSON(data *analyzer.FinalOutput) ([]byte, error) {
	return json.Marshal(data)
}
