package analyzer

import (
	"math"
	"time"
)

// CalculateDistance は2つの緯度経度間の距離（メートル）をハバースの公式を用いて計算します。
func CalculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0 // 地球の半径 (m)
	radLat1 := lat1 * math.Pi / 180.0
	radLat2 := lat2 * math.Pi / 180.0
	diffLat := (lat2 - lat1) * math.Pi / 180.0
	diffLon := (lon2 - lon1) * math.Pi / 180.0

	a := math.Sin(diffLat/2.0)*math.Sin(diffLat/2.0) +
		math.Cos(radLat1)*math.Cos(radLat2)*
			math.Sin(diffLon/2.0)*math.Sin(diffLon/2.0)
	c := 2.0 * math.Atan2(math.Sqrt(a), math.Sqrt(1.0-a))

	return R * c
}

// SmoothAltitudes は指定された秒数の窓幅で、標高データの移動平均を計算して平滑化します。
func SmoothAltitudes(records []RawRecord, altitudes []float64, windowSec int) []float64 {
	n := len(records)
	if n == 0 {
		return nil
	}
	smoothed := make([]float64, n)
	halfWindow := time.Duration(windowSec/2) * time.Second

	for i, r := range records {
		sum := 0.0
		count := 0
		t := r.Timestamp

		// 前方のレコードを集計
		for j := i; j >= 0; j-- {
			if t.Sub(records[j].Timestamp) > halfWindow {
				break
			}
			sum += altitudes[j]
			count++
		}
		// 後方のレコードを集計
		for j := i + 1; j < n; j++ {
			if records[j].Timestamp.Sub(t) > halfWindow {
				break
			}
			sum += altitudes[j]
			count++
		}

		if count > 0 {
			smoothed[i] = sum / float64(count)
		} else {
			smoothed[i] = altitudes[i]
		}
	}
	return smoothed
}

// Downsample は指定された間隔（秒）で ProcessedPoint のスライスを間引きます。
func Downsample(points []ProcessedPoint, intervalSec int) []ProcessedPoint {
	n := len(points)
	if n <= 1 {
		return points
	}

	var result []ProcessedPoint
	result = append(result, points[0])
	lastElapsed := points[0].ElapsedSec

	for i := 1; i < n; i++ {
		// 指定した秒数以上経過している場合に採用
		if points[i].ElapsedSec-lastElapsed >= int64(intervalSec) {
			result = append(result, points[i])
			lastElapsed = points[i].ElapsedSec
		}
	}

	// 軌跡が途切れないように、最後のデータポイントは必ず含める
	if result[len(result)-1].ElapsedSec != points[n-1].ElapsedSec {
		result = append(result, points[n-1])
	}

	return result
}
