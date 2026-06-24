package analyzer

import "time"

type RawRecord struct {
	Timestamp      time.Time
	Latitude       float64
	Longitude      float64
	DeviceAltitude float64
	Power          int
	HeartRate      int
}

type ProcessedPoint struct {
	Coordinate [3]float64 `json:"coordinate"` // [lng, lat, corrected_alt]
	Slope      float64    `json:"slope"`      // 平滑化済み斜度 (%)
	Power      int        `json:"power"`      // パワー (W)
	HeartRate  int        `json:"heartRate"`  // 心拍数 (bpm)
	IsTunnel   bool       `json:"isTunnel"`   // トンネルフラグ
	ElapsedSec int64      `json:"elapsedSec"` // 開始時からの経過秒数
}

type FinalOutput struct {
	GeometryPath [][]float64      `json:"geometryPath"`
	Attributes   []ProcessedPoint `json:"attributes"`
}
