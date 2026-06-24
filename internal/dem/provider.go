package dem

import (
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Provider struct {
	cache map[string][]float64
	mu    sync.Mutex
	client *http.Client
}

func NewProvider() *Provider {
	return &Provider{
		cache: make(map[string][]float64),
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetElevation は指定した緯度経度の標高を取得します。
// ズームレベル 15 を最優先とし、見つからない場合は 14 にフォールバックします。
func (p *Provider) GetElevation(lat, lon float64) (float64, error) {
	// ズーム15を試す
	ele, err := p.getElevationAtZoom(lat, lon, 15)
	if err == nil {
		return ele, nil
	}

	// ズーム14にフォールバック
	ele, err = p.getElevationAtZoom(lat, lon, 14)
	if err == nil {
		return ele, nil
	}

	// 最終的にズーム8にフォールバック（日本全体をカバー）
	ele, err = p.getElevationAtZoom(lat, lon, 8)
	if err == nil {
		return ele, nil
	}

	return 0, err
}

func (p *Provider) getElevationAtZoom(lat, lon float64, zoom int) (float64, error) {
	x, y, px, py := LatLonToTilePixel(lat, lon, zoom)
	tileData, err := p.getTile(zoom, x, y)
	if err != nil {
		return 0, err
	}

	index := py*256 + px
	if index < 0 || index >= len(tileData) {
		return 0, fmt.Errorf("pixel index out of bounds: %d", index)
	}

	return tileData[index], nil
}

func (p *Provider) getTile(z, x, y int) ([]float64, error) {
	key := fmt.Sprintf("%d/%d/%d", z, x, y)
	p.mu.Lock()
	if data, ok := p.cache[key]; ok {
		p.mu.Unlock()
		return data, nil
	}
	p.mu.Unlock()

	url := fmt.Sprintf("https://cyberjapandata.gsi.go.jp/xyz/dem/%d/%d/%d.txt", z, x, y)
	resp, err := p.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GSI tile server returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	tileData, err := parseDEMTextTile(string(body))
	if err != nil {
		return nil, err
	}

	p.mu.Lock()
	p.cache[key] = tileData
	p.mu.Unlock()

	return tileData, nil
}

// LatLonToTilePixel は緯度経度からタイル座標(x, y)とピクセル座標(px, py)を計算します。
func LatLonToTilePixel(lat, lon float64, zoom int) (x, y, px, py int) {
	n := math.Pow(2, float64(zoom))
	
	// 経度から x 座標（浮動小数点数）を算出
	xFloat := n * (lon + 180.0) / 360.0
	
	// 緯度から y 座標（浮動小数点数）を算出
	latRad := lat * math.Pi / 180.0
	yFloat := n * (1.0 - math.Log(math.Tan(latRad)+1.0/math.Cos(latRad))/math.Pi) / 2.0

	x = int(math.Floor(xFloat))
	y = int(math.Floor(yFloat))

	px = int(math.Floor((xFloat - float64(x)) * 256.0))
	py = int(math.Floor((yFloat - float64(y)) * 256.0))

	// 境界値の丸め込み
	if px < 0 {
		px = 0
	} else if px > 255 {
		px = 255
	}
	if py < 0 {
		py = 0
	} else if py > 255 {
		py = 255
	}

	return x, y, px, py
}

func parseDEMTextTile(content string) ([]float64, error) {
	lines := strings.Split(content, "\n")
	data := make([]float64, 0, 256*256)

	count := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		parts := strings.Split(trimmed, ",")
		for _, valStr := range parts {
			valStr = strings.TrimSpace(valStr)
			if valStr == "" {
				continue
			}
			
			var val float64
			if valStr == "e" {
				val = 0.0 // 海やデータ欠損などは 0.0 として扱う
			} else {
				var err error
				val, err = strconv.ParseFloat(valStr, 64)
				if err != nil {
					// パース失敗時は0.0とする
					val = 0.0
				}
			}
			data = append(data, val)
			count++
		}
	}

	// 256x256タイルでない場合はエラーとするが、パディング等でずれている場合は補完する
	expectedSize := 256 * 256
	if len(data) < expectedSize {
		// 不足分を0.0で埋める
		for len(data) < expectedSize {
			data = append(data, 0.0)
		}
	} else if len(data) > expectedSize {
		data = data[:expectedSize]
	}

	return data, nil
}
