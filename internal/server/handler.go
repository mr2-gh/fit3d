package server

import (
	"net/http"
)

// processedData は起動時に処理されたJSONデータをメモリ保持します
var processedData []byte

// SetProcessedData はパースおよび補正済みのJSONデータをサーバーに登録します。
func SetProcessedData(data []byte) {
	processedData = data
}

// DataHandler は `/api/data` に対するリクエストを処理し、JSONデータを返します。
func DataHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// 開発用Viteサーバー等からのアクセスに備えてCORSを許可
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if processedData == nil {
		http.Error(w, `{"error": "data not loaded yet"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(processedData)
}
