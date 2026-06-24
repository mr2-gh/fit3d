import React, { useEffect, useRef, useState } from 'react';
import { useActivity } from '../../context/ActivityContext';
import maplibregl from 'maplibre-gl';
import 'maplibre-gl/dist/maplibre-gl.css';
import { MapboxOverlay } from '@deck.gl/mapbox';
import { PathLayer, ScatterplotLayer } from '@deck.gl/layers';

export const Map3D: React.FC = () => {
  const { data, hoveredIndex, exaggeration } = useActivity();
  const mapContainer = useRef<HTMLDivElement>(null);
  const mapRef = useRef<maplibregl.Map | null>(null);
  const overlayRef = useRef<MapboxOverlay | null>(null);
  
  // パルスアニメーション用の状態
  const [pulseRadius, setPulseRadius] = useState(10);

  useEffect(() => {
    let animId: number;
    const animate = () => {
      setPulseRadius((r) => (r >= 35 ? 8 : r + 0.6));
      animId = requestAnimationFrame(animate);
    };
    animate();
    return () => cancelAnimationFrame(animId);
  }, []);

  // Maplibreの初期化
  useEffect(() => {
    if (!mapContainer.current || !data || data.attributes.length === 0) return;

    // 軌跡の境界（バウンディングボックス）を計算し、フィットさせる
    const lats = data.attributes.map((p) => p.coordinate[1]);
    const lons = data.attributes.map((p) => p.coordinate[0]);
    const minLat = Math.min(...lats);
    const maxLat = Math.max(...lats);
    const minLon = Math.min(...lons);
    const maxLon = Math.max(...lons);

    const map = new maplibregl.Map({
      container: mapContainer.current,
      style: {
        version: 8,
        sources: {
          'carto-dark': {
            type: 'raster',
            tiles: ['https://basemaps.cartocdn.com/dark_all/{z}/{x}/{y}{r}.png'],
            tileSize: 256,
            attribution: '&copy; OpenStreetMap &copy; CARTO',
          },
        },
        layers: [
          {
            id: 'carto-dark-layer',
            type: 'raster',
            source: 'carto-dark',
          },
        ],
      },
      bounds: [minLon, minLat, maxLon, maxLat],
      fitBoundsOptions: { padding: 50 },
      pitch: 55, // 3D地形がより際立つようにデフォルトピッチを少し上げる
      bearing: -20,
    });

    mapRef.current = map;

    // 地図の読込完了時に 3D Terrain を設定
    map.on('style.load', () => {
      map.addSource('terrain-source', {
        type: 'raster-dem',
        tiles: ['https://s3.amazonaws.com/elevation-tiles-prod/terrarium/{z}/{x}/{y}.png'],
        tileSize: 256,
        encoding: 'terrarium',
        maxzoom: 15,
      });
      map.setTerrain({ source: 'terrain-source', exaggeration: exaggeration });
    });

    // Deck.glのMapboxOverlayを作成
    const overlay = new MapboxOverlay({
      layers: [],
    });
    overlayRef.current = overlay;
    map.addControl(overlay as any);

    return () => {
      map.remove();
    };
  }, [data]);

  // 高度誇張（exaggeration）の動的変更を Maplibre の Terrain に反映
  useEffect(() => {
    const map = mapRef.current;
    if (map && map.getSource('terrain-source')) {
      map.setTerrain({ source: 'terrain-source', exaggeration: exaggeration });
    }
  }, [exaggeration]);

  // レイヤーの更新
  useEffect(() => {
    if (!overlayRef.current || !data) return;

    // 斜度から色を決定するヘルパー
    const getColorFromSlope = (slope: number): [number, number, number] => {
      if (slope <= -5) return [0, 128, 255];      // 濃い青 (下り)
      if (slope < 0) return [0, 255, 255];        // 水色 (緩やかな下り)
      if (slope === 0) return [0, 255, 128];      // 黄緑 (平坦)
      if (slope <= 3) return [200, 255, 0];       // 黄緑〜黄
      if (slope <= 6) return [255, 220, 0];       // 黄〜オレンジ
      if (slope <= 10) return [255, 128, 0];      // オレンジ
      return [255, 0, 0];                         // 赤 (激坂)
    };

    // 軌跡を隣接ポイント同士のセグメントに変換
    const segments: any[] = [];
    for (let i = 0; i < data.attributes.length - 1; i++) {
      const p1 = data.attributes[i];
      const p2 = data.attributes[i + 1];
      segments.push({
        path: [p1.coordinate, p2.coordinate],
        slope: p1.slope,
        power: p1.power,
        isTunnel: p1.isTunnel && p2.isTunnel, // 両方がトンネルならトンネルとする
      });
    }

    // PathLayer（軌跡）
    const pathLayer = new PathLayer({
      id: 'activity-path',
      data: segments,
      // 軌跡の各頂点のZ座標（標高）に高度誇張倍率を乗算
      getPath: (d) => d.path.map((pt: any) => [pt[0], pt[1], pt[2] * exaggeration]),
      getColor: (d) =>
        d.isTunnel ? [180, 180, 250, 60] : getColorFromSlope(d.slope),
      getWidth: (d) => Math.max(3, d.power / 40.0), // パワーが大きいほど太く
      widthScale: 1,
      widthMinPixels: 2,
      widthMaxPixels: 15,
      capRounded: true,
      jointRounded: true,
      updateTriggers: {
        getPath: [exaggeration],
        getColor: [data],
        getWidth: [data],
      },
    });

    // 相互同期アバター（光るピン）
    const avatarLayers: any[] = [];
    if (hoveredIndex !== null && hoveredIndex < data.attributes.length) {
      const p = data.attributes[hoveredIndex];
      const pos = p.coordinate;

      // 外側のパルス（波紋）
      const pulseOpacity = Math.max(0, (35 - pulseRadius) / 27);
      const pulseColor = p.isTunnel ? [200, 200, 255] : [255, 255, 0];
      avatarLayers.push(
        new ScatterplotLayer({
          id: 'avatar-pulse',
          data: [{ position: pos }],
          // アバターのZ座標（標高）にも高度誇張倍率を乗算して軌跡と位置を合わせる
          getPosition: (d) => [d.position[0], d.position[1], d.position[2] * exaggeration],
          getRadius: () => pulseRadius,
          getFillColor: [...pulseColor, pulseOpacity * 255] as any,
          radiusScale: 1,
          radiusMinPixels: 5,
          radiusMaxPixels: 60,
          updateTriggers: {
            getPosition: [exaggeration],
          }
        })
      );

      // 内側の中心のコア（強く光る点）
      avatarLayers.push(
        new ScatterplotLayer({
          id: 'avatar-core',
          data: [{ position: pos }],
          getPosition: (d) => [d.position[0], d.position[1], d.position[2] * exaggeration],
          getRadius: () => 6,
          getFillColor: p.isTunnel ? [150, 150, 255] : [255, 255, 0],
          getLineColor: [255, 255, 255],
          lineWidthMinPixels: 1.5,
          stroked: true,
          radiusScale: 1,
          updateTriggers: {
            getPosition: [exaggeration],
          }
        })
      );
    }

    overlayRef.current.setProps({
      layers: [pathLayer, ...avatarLayers],
    });
  }, [data, hoveredIndex, pulseRadius, exaggeration]);

  return (
    <div className="map-wrapper-3d">
      <div ref={mapContainer} className="map-element" />
      {/* 凡例 (Legend) */}
      <div className="map-legend">
        <div className="legend-title">3D Visualizer 凡例</div>
        
        <div className="legend-section">
          <div className="legend-section-title">斜度 (%)</div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#0080ff' }} />
            <span className="legend-text">&le; -5% (下り)</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#00ffff' }} />
            <span className="legend-text">-5% ~ 0%</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#00ff80' }} />
            <span className="legend-text">0% (平坦)</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#c8ff00' }} />
            <span className="legend-text">1% ~ 3%</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#ffdc00' }} />
            <span className="legend-text">4% ~ 6%</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#ff8000' }} />
            <span className="legend-text">7% ~ 10%</span>
          </div>
          <div className="legend-item">
            <span className="legend-color-dot" style={{ backgroundColor: '#ff0000' }} />
            <span className="legend-text">&gt; 10% (激坂)</span>
          </div>
        </div>

        <div className="legend-section" style={{ borderTop: '1px solid rgba(255,255,255,0.08)', paddingTop: '8px' }}>
          <div className="legend-section-title">区間 / 太さ</div>
          <div className="legend-item">
            <span className="legend-line-dot" style={{ backgroundColor: 'rgba(180, 180, 250, 0.3)', border: '1px dashed rgba(255,255,255,0.4)' }} />
            <span className="legend-text">トンネル区間</span>
          </div>
          <div className="legend-item">
            <span className="legend-line-dot" style={{ background: 'linear-gradient(to right, #ff0000, #ff8000)' }} />
            <span className="legend-text">太さ: パワー (W)</span>
          </div>
        </div>
      </div>
    </div>
  );
};
