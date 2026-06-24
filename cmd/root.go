package cmd

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"fit3d/config"
	"fit3d/internal/analyzer"
	"fit3d/internal/dem"
	"fit3d/internal/exporter"
	"fit3d/internal/server"
)

var (
	port     int
	interval int
	window   int
)

var rootCmd = &cobra.Command{
	Use:   "fit3d <path_to_fit_file>",
	Short: "FITファイルを解析し、国土地理院DEMで標高・トンネルを補正した上で3Dで可視化します",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fitPath := args[0]

		fmt.Printf("Analyzing FIT file: %s...\n", fitPath)
		rawRecords, err := analyzer.ParseFitFile(fitPath)
		if err != nil {
			return fmt.Errorf("failed to parse FIT file: %w", err)
		}
		if len(rawRecords) == 0 {
			return fmt.Errorf("no valid position records found in FIT file")
		}
		fmt.Printf("Successfully parsed %d records.\n", len(rawRecords))

		fmt.Println("Fetching elevation data from GSI and applying tunnel corrections...")
		demProvider := dem.NewProvider()
		
		finalOutput, err := analyzer.ProcessActivity(rawRecords, demProvider, interval, window)
		if err != nil {
			return fmt.Errorf("failed to process activity: %w", err)
		}
		fmt.Printf("Processing complete. Generated %d downsampled trajectory points.\n", len(finalOutput.Attributes))

		jsonData, err := exporter.ExportToJSON(finalOutput)
		if err != nil {
			return fmt.Errorf("failed to export data to JSON: %w", err)
		}

		server.SetProcessedData(jsonData)

		staticHandler, err := server.GetStaticFileServer()
		if err != nil {
			return fmt.Errorf("failed to initialize static file handler: %w", err)
		}

		mux := http.NewServeMux()
		mux.Handle("/", staticHandler)
		mux.HandleFunc("/api/data", server.DataHandler)

		addr := fmt.Sprintf(":%d", port)
		srv := &http.Server{
			Addr:    addr,
			Handler: mux,
		}

		url := fmt.Sprintf("http://localhost:%d", port)
		go func() {
			time.Sleep(800 * time.Millisecond) // サーバー起動待ち
			fmt.Printf("Opening browser at %s\n", url)
			if err := openBrowser(url); err != nil {
				fmt.Printf("Failed to open browser: %v. Please access the URL manually.\n", err)
			}
		}()

		fmt.Printf("Starting local web server on port %d...\n", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return fmt.Errorf("web server error: %w", err)
		}

		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.Flags().IntVarP(&port, "port", "p", config.DefaultPort, "ローカルサーバーの起動ポート")
	rootCmd.Flags().IntVarP(&interval, "interval", "i", config.DefaultInterval, "サンプリング間引き間隔（秒）")
	rootCmd.Flags().IntVarP(&window, "window", "w", config.DefaultWindow, "斜度平滑化用の移動平均窓幅（秒）")
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // "linux"
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
