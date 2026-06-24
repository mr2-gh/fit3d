# Fit3D Visualizer (`fit3d-cli`)

`fit3d-cli` は、サイクルコンピューターやスマートウォッチなどのスポーツデバイスで記録された **`FIT` 形式のアクティビティデータ** を解析し、国土地理院の標高データ（DEM）を用いて補正を行った上で、ブラウザ上の美しい **3D マップ** でルートと各種走行データを可視化するコマンドラインツールです。

特に、山岳ルートやトンネルを含むルートでの高度データのノイズや、トンネル通過時の標高の「跳ね上がり」を自動で検知・補正する強力なアルゴリズムを搭載しています。

---

## 🌟 主な機能

*   **FIT ファイルの解析**: `.fit` ファイルのパースを行い、位置情報（緯度経度）、高度、パワー、心拍数、タイムスタンプを抽出します。
*   **国土地理院 DEM 連携**: 緯度経度から自動的に国土地理院のデジタル標高モデル（DEM）タイル（ズームレベル15を最優先、14および8に自動フォールバック）を取得し、正確な地表高度を求めます。
*   **トンネル自動検知 & 標高補正**: デバイスの気圧高度とDEM地表標高の乖離を分析し、トンネル区間を自動検出。トンネル内の標高データを、トンネルの入り口と出口の標高から走行距離に基づいて線形補完します（詳細は後述）。
*   **高度平滑化 & 斜度算出**: 移動平均を用いて標高データのノイズを除去し、各地点の正確な斜度（%）を算出します。
*   **3D インタラクティブ Web UI**:
    *   Vite + React + Deck.gl + MapLibre GL を使用した、美しくレスポンシブな 3D ルート表示。
    *   3D 空間での高度スケールの動的変更（等倍、1.5x、2.0x、3.0x、5.0x）。
    *   走行距離、走行時間、獲得標高、パワー、最大斜度などの主要統計のダッシュボード表示。
    *   Recharts を用いた、ルートと完全に同期するタイムラインチャート（パワー、心拍数、斜度など）。

---

## ⚙️ 前提条件

*   **Go**: `v1.26.4` 以上
*   **Node.js**: フロントエンドの開発または手動ビルドを行う場合

---

## 📦 ビルド手順

本ツールは、フロントエンドのビルド成果物を Go バイナリ内に埋め込む（`go:embed`）ため、以下の手順でビルドを行います。

### 1. フロントエンドのビルド
```bash
cd frontend
npm install
npm run build
cd ..
```
※ ビルドされたアセットは `internal/server/dist`（または `frontend/dist`）に出力され、Go 側から参照されます。

### 2. バックエンド（CLI）のビルド
```bash
go build -o fit3d main.go
```
これで、独立して実行可能な `fit3d` バイナリがルートディレクトリに生成されます。

---

## 🚀 使用方法

解析したい FIT ファイルのパスを指定して実行します。

```bash
./fit3d <path_to_fit_file>
```

実行すると、自動的に処理が実行され、組み込みのローカル Web サーバーが起動し、ブラウザ（デフォルト: `http://localhost:8080`）で 3D 可視化ダッシュボードが自動的に開きます。

### コマンドラインオプション

以下のフラグを指定することで、解析パラメータや起動ポートを変更できます。

```bash
Flags:
  -p, --port int       ローカルサーバーの起動ポート (デフォルト: 8080)
  -i, --interval int   サンプリング間引き間隔（秒） (デフォルト: 3)
  -w, --window int     斜度平滑化用の移動平均窓幅（秒） (デフォルト: 5)
  -h, --help           ヘルプを表示
```

例：ポート `9000` で、移動平均の窓幅を `10` 秒に設定して実行する場合：
```bash
./fit3d -p 9000 -w 10 path/to/activity.fit
```

---

## 🔍 技術的背景（標高・トンネル補正アルゴリズム）

GPS デバイスやサイクルコンピューターで記録された高度データは、気圧変化やGPSの誤差により不正確になることが多く、またトンネル内では地表標高（DEM）と一致しない問題があります。`fit3d-cli` はこれを以下のアルゴリズムで解決しています。

### 1. トンネル検知と線形補間
山を貫くトンネルを通過する際、地表標高（DEM）は山頂の高度を指すのに対し、デバイスの気圧高度はトンネル内部の実高度を指すため、両者に大きな**乖離（差分）**が生じます。

```mermaid
graph TD
    A[乖離 diff = DEM標高 - デバイス高度] --> B{diff >= 15m?}
    B -- Yes --> C[トンネルコア区間の候補開始]
    B -- No --> H[通常区間としてDEM標高を採用]
    C --> D[前後で乖離が 3m 未満になる進入点・脱出点を探索]
    D --> E{進入点〜脱出点の継続時間が 10秒以上?}
    E -- Yes --> F[トンネル区間として認定]
    E -- No --> H
    F --> G[進入点と脱出点のDEM標高から、累積走行距離を基に標高を線形補間]
```

*   **判定パラメータ** (変更は [config/config.go](file:///Users/toshi/Documents/repos/fit3d-cli/config/config.go) を参照):
    *   `TunnelAltitudeDiffThreshold` (デフォルト `15.0m`): この値以上の乖離がある区間をトンネルのコアとみなします。
    *   `TunnelExitDiffThreshold` (デフォルト `3.0m`): コア区間の前後で、乖離がこの値未満になるポイントを進入点および脱出点（トンネルの坑口）とみなします。
    *   `TunnelMinDurationSec` (デフォルト `10秒`): 進入〜脱出がこの時間以上続く場合にのみトンネルとして認定します。
*   **補間処理**: トンネル区間内の標高は、山頂のDEM高度を使用するのではなく、進入点と脱出点の標高を結ぶ直線をベースに、累積走行距離に応じて**線形補間**します。これにより、3D マップ上でルートが山を突き抜けるように美しく描画されます。

### 2. 標高の平滑化
補正後の標高データに対して、指定された窓幅（デフォルト `5秒`）で移動平均を適用します。これにより、短いスパンでの細かな高度ノイズが除去されます。

### 3. 斜度（%）の計算
平滑化された高度データ $h$ と、地点間の累積距離 $d$ から、各ポイントの瞬時斜度を算出します。
$$\text{Slope} = \frac{\Delta h}{\Delta d} \times 100$$
なお、1メートル以上の移動がある場合のみ計算し、急峻すぎるデータ（ノイズ）を防ぐため斜度値は `-35%` 〜 `+35%` の間に制限されます。

---

## 📁 ディレクトリ構成

*   [main.go](file:///Users/toshi/Documents/repos/fit3d-cli/main.go): アプリケーションのエントリーポイント。
*   [cmd/](file:///Users/toshi/Documents/repos/fit3d-cli/cmd/): CLI コマンド（Cobra）の実装。
    *   [root.go](file:///Users/toshi/Documents/repos/fit3d-cli/cmd/root.go): 引数のパース、解析パイプラインの実行、Webサーバーの起動。
*   [config/](file:///Users/toshi/Documents/repos/fit3d-cli/config/): 
    *   [config.go](file:///Users/toshi/Documents/repos/fit3d-cli/config/config.go): ポート、サンプリング間隔、トンネル検知パラメータの定義。
*   [internal/](file:///Users/toshi/Documents/repos/fit3d-cli/internal/):
    *   [analyzer/](file:///Users/toshi/Documents/repos/fit3d-cli/internal/analyzer/): FITパース、トンネル補正、平滑化、斜度算出などを行うコア解析モジュール。
    *   [dem/](file:///Users/toshi/Documents/repos/fit3d-cli/internal/dem/): 国土地理院のDEM（デジタル標高モデル）テキストタイルをダウンロードし、緯度経度から標高を抽出するプロバイダー。
    *   [exporter/](file:///Users/toshi/Documents/repos/fit3d-cli/internal/exporter/): 解析結果をフロントエンド用JSONへ書き出すエクスポーター。
    *   [server/](file:///Users/toshi/Documents/repos/fit3d-cli/internal/server/): 組み込みWebサーバーおよびAPIハンドラー。ビルドされたフロントエンド資産をバイナリに埋め込みます。
*   [frontend/](file:///Users/toshi/Documents/repos/fit3d-cli/frontend/): React + TypeScript + Vite 製の Web アプリケーション。
    *   `src/features/map3d/`: Deck.gl / MapLibre GL を用いた 3D マップ描画コンポーネント。
    *   `src/features/chart/`: Recharts を用いた高度・パワー・心拍数の同期グラフ。
