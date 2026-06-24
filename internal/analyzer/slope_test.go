package analyzer

import (
	"math"
	"testing"
	"time"
)

func TestCalculateDistance(t *testing.T) {
	// 東京駅と横浜駅の座標
	lat1, lon1 := 35.681236, 139.767125
	lat2, lon2 := 35.465786, 139.622313

	dist := CalculateDistance(lat1, lon1, lat2, lon2)
	
	// ２点間の直線距離はおよそ27〜28km
	expectedMin := 26000.0
	expectedMax := 29000.0

	if dist < expectedMin || dist > expectedMax {
		t.Errorf("Expected distance between Tokyo and Yokohama to be between %f and %f, but got %f", expectedMin, expectedMax, dist)
	}
}

func TestSmoothAltitudes(t *testing.T) {
	startTime := time.Now()
	records := []RawRecord{
		{Timestamp: startTime},
		{Timestamp: startTime.Add(1 * time.Second)},
		{Timestamp: startTime.Add(2 * time.Second)},
		{Timestamp: startTime.Add(3 * time.Second)},
		{Timestamp: startTime.Add(4 * time.Second)},
	}
	altitudes := []float64{10.0, 12.0, 15.0, 18.0, 20.0}
	
	// 5秒の窓幅（各点の前後2秒が集計対象）
	// 各点で前後すべてのデータが窓内に入る
	// 例: インデックス2 (15.0) の前後2秒は インデックス0 (10.0) から 4 (20.0) まで。平均は 15.0
	smoothed := SmoothAltitudes(records, altitudes, 5)

	if len(smoothed) != len(altitudes) {
		t.Fatalf("Expected length %d, got %d", len(altitudes), len(smoothed))
	}

	expectedCenterAlt := 15.0
	if math.Abs(smoothed[2]-expectedCenterAlt) > 0.001 {
		t.Errorf("Expected smoothed altitude at index 2 to be %f, got %f", expectedCenterAlt, smoothed[2])
	}
}

func TestDownsample(t *testing.T) {
	points := []ProcessedPoint{
		{ElapsedSec: 0},
		{ElapsedSec: 1},
		{ElapsedSec: 2},
		{ElapsedSec: 3},
		{ElapsedSec: 4},
		{ElapsedSec: 5},
	}

	// 2秒間隔でダウンサンプリング
	// 期待される ElapsedSec: 0, 2, 4, 5 (最後の5は必ず含まれる)
	downsampled := Downsample(points, 2)

	expectedSecs := []int64{0, 2, 4, 5}
	if len(downsampled) != len(expectedSecs) {
		t.Fatalf("Expected length %d, got %d", len(expectedSecs), len(downsampled))
	}

	for i, s := range expectedSecs {
		if downsampled[i].ElapsedSec != s {
			t.Errorf("Expected elapsed sec at index %d to be %d, got %d", i, s, downsampled[i].ElapsedSec)
		}
	}
}
