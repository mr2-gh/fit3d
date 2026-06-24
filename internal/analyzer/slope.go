package analyzer

import (
	"time"

	"fit3d/config"
	"fit3d/internal/dem"
)

// ProcessActivity は RawRecord の配列をパース・補正して ProcessedPoint の配列と軌跡パスを生成します。
func ProcessActivity(records []RawRecord, demProvider *dem.Provider, intervalSec, windowSec int) (*FinalOutput, error) {
	n := len(records)
	if n == 0 {
		return &FinalOutput{}, nil
	}

	// 1. 各ポイントのDEM地表標高を取得
	demAlts := make([]float64, n)
	for i, r := range records {
		alt, err := demProvider.GetElevation(r.Latitude, r.Longitude)
		if err != nil {
			// DEMの取得に失敗した場合はデバイスの標高を使用する
			demAlts[i] = r.DeviceAltitude
		} else {
			demAlts[i] = alt
		}
	}

	// 2. 累積距離の計算
	distances := make([]float64, n)
	cumDist := 0.0
	distances[0] = 0.0
	for i := 1; i < n; i++ {
		d := CalculateDistance(records[i-1].Latitude, records[i-1].Longitude, records[i].Latitude, records[i].Longitude)
		cumDist += d
		distances[i] = cumDist
	}

	// 3. トンネル検知と標高の補正
	isTunnel := make([]bool, n)
	correctedAlts := make([]float64, n)
	copy(correctedAlts, demAlts) // 初期値はDEM標高で埋める

	// 乖離度 diff = DEM標高 - デバイス気圧高度
	// 山の下（トンネル内）を通る際は、地表（DEM）がデバイスの高度より著しく高くなる。
	// よって、diff >= config.TunnelAltitudeDiffThreshold (デフォルト15m) をトンネル内部候補とする。
	for i := 0; i < n; {
		diff := demAlts[i] - records[i].DeviceAltitude
		if diff >= config.TunnelAltitudeDiffThreshold {
			// トンネルコア区間（乖離15m以上の連続区間）の開始・終了インデックスを決定
			startCore := i
			endCore := i
			for endCore+1 < n && (demAlts[endCore+1]-records[endCore+1].DeviceAltitude) >= config.TunnelAltitudeDiffThreshold {
				endCore++
			}

			// コア区間の前後で、乖離が config.TunnelExitDiffThreshold (デフォルト3m) 未満になる進入点と脱出点を探す
			enterIdx := startCore
			for enterIdx > 0 {
				d := demAlts[enterIdx] - records[enterIdx].DeviceAltitude
				if d < config.TunnelExitDiffThreshold {
					break
				}
				enterIdx--
			}

			exitIdx := endCore
			for exitIdx+1 < n {
				d := demAlts[exitIdx] - records[exitIdx].DeviceAltitude
				if d < config.TunnelExitDiffThreshold {
					break
				}
				exitIdx++
			}

			// トンネル判定（継続時間が一定秒数以上）
			duration := records[exitIdx].Timestamp.Sub(records[enterIdx].Timestamp)
			if duration >= time.Duration(config.TunnelMinDurationSec)*time.Second {
				// トンネル区間としてマーク
				for k := enterIdx; k <= exitIdx; k++ {
					isTunnel[k] = true
				}

				// トンネル区間内の標高を、進入点と脱出点の標高（DEM）から、累積走行距離に基づいて線形補間
				distStart := distances[enterIdx]
				distEnd := distances[exitIdx]
				altStart := demAlts[enterIdx]
				altEnd := demAlts[exitIdx]
				distDiff := distEnd - distStart

				for k := enterIdx + 1; k < exitIdx; k++ {
					if distDiff > 0.1 {
						ratio := (distances[k] - distStart) / distDiff
						correctedAlts[k] = altStart + ratio*(altEnd-altStart)
					} else {
						correctedAlts[k] = (altStart + altEnd) / 2.0
					}
				}
			}
			// 走査インデックスを脱出点の次に進める
			i = exitIdx + 1
		} else {
			i++
		}
	}

	// 4. 補正済み標高に対して、移動平均による平滑化を実行
	smoothedAlts := SmoothAltitudes(records, correctedAlts, windowSec)

	// 5. 斜度（%）の算出
	slopes := make([]float64, n)
	for i := 0; i < n; i++ {
		prevIdx := i - 1
		nextIdx := i + 1
		if prevIdx < 0 {
			prevIdx = 0
		}
		if nextIdx >= n {
			nextIdx = n - 1
		}

		distDiff := distances[nextIdx] - distances[prevIdx]
		altDiff := smoothedAlts[nextIdx] - smoothedAlts[prevIdx]

		if distDiff > 1.0 { // 1メートル以上の移動がある場合のみ斜度を計算
			slopes[i] = (altDiff / distDiff) * 100.0
			// 斜度のノイズを制限（例: -35% 〜 +35%）
			if slopes[i] > 35.0 {
				slopes[i] = 35.0
			} else if slopes[i] < -35.0 {
				slopes[i] = -35.0
			}
		} else {
			if i > 0 {
				slopes[i] = slopes[i-1]
			} else {
				slopes[i] = 0.0
			}
		}
	}

	// 6. 経過時間の計算と ProcessedPoint の生成
	startTime := records[0].Timestamp
	points := make([]ProcessedPoint, n)
	for i, r := range records {
		elapsed := r.Timestamp.Sub(startTime) / time.Second
		points[i] = ProcessedPoint{
			Coordinate: [3]float64{r.Longitude, r.Latitude, smoothedAlts[i]},
			Slope:      slopes[i],
			Power:      r.Power,
			HeartRate:  r.HeartRate,
			IsTunnel:   isTunnel[i],
			ElapsedSec: int64(elapsed),
		}
	}

	// 7. 指定サンプリング間隔による間引き（ダウンサンプリング）
	downsampledPoints := Downsample(points, intervalSec)

	// 3D PathLayer 用の連続した geometryPath を生成
	geometryPath := make([][]float64, len(downsampledPoints))
	for i, p := range downsampledPoints {
		geometryPath[i] = []float64{p.Coordinate[0], p.Coordinate[1], p.Coordinate[2]}
	}

	return &FinalOutput{
		GeometryPath: geometryPath,
		Attributes:   downsampledPoints,
	}, nil
}
