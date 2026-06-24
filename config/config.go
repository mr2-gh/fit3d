package config

import "time"

// システム設定の定数とパラメータ
const (
	DefaultPort     = 8080
	DefaultInterval = 3 // サンプリング間隔（秒）
	DefaultWindow   = 5 // 斜度平滑化用の移動平均窓幅（秒）

	// 国土地理院の標高タイル（テキスト形式）のベースURL
	GSIDEMBaseURL = "https://cyberjapandata.gsi.go.jp/xyz/dem"
	
	// キャッシュの有効期限（今回の実行中のみメモリキャッシュで保持）
	CacheCleanupInterval = 10 * time.Minute

	// トンネル検知用のパラメータ
	TunnelAltitudeDiffThreshold = 15.0 // デバイス気圧高度とDEM標高の乖離閾値（メートル）
	TunnelExitDiffThreshold     = 3.0  // トンネルの出入り口とみなす乖離の閾値（メートル）
	TunnelMinDurationSec        = 10   // トンネルとみなす最小継続時間（秒）
)
