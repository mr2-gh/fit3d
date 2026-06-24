package analyzer

import (
	"math"
	"os"
	"time"

	"github.com/tormoder/fit"
)

// ParseFitFile は指定されたFITファイルを読み込み、必要なレコードを抽出します。
func ParseFitFile(filePath string) ([]RawRecord, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	fitFile, err := fit.Decode(file)
	if err != nil {
		return nil, err
	}

	activity, err := fitFile.Activity()
	if err != nil {
		return nil, err
	}

	var rawRecords []RawRecord
	for _, record := range activity.Records {
		// 位置データ（緯度・経度）が存在しない場合はスキップ
		if record.PositionLat.Invalid() || record.PositionLong.Invalid() {
			continue
		}

		// セミサークルから度（Degrees）に変換
		lat := record.PositionLat.Degrees()
		lon := record.PositionLong.Degrees()

		// 標高（Altitude）を取得し、無効な値（NaNなど）は0.0とする
		alt := record.GetAltitudeScaled()
		if math.IsNaN(alt) {
			alt = 0.0
		}

		// パワーの取得（無効値チェック）
		power := 0
		if record.Power != 0xFFFF {
			power = int(record.Power)
		}

		// 心拍数の取得（無効値チェック）
		hr := 0
		if record.HeartRate != 0xFF {
			hr = int(record.HeartRate)
		}

		// タイムスタンプ
		ts := time.Time{}
		if !record.Timestamp.IsZero() {
			ts = record.Timestamp
		}

		rawRecords = append(rawRecords, RawRecord{
			Timestamp:      ts,
			Latitude:       lat,
			Longitude:      lon,
			DeviceAltitude: alt,
			Power:          power,
			HeartRate:      hr,
		})
	}

	return rawRecords, nil
}
