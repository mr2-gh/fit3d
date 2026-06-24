import React, { useRef } from 'react';
import { useActivity } from '../../context/ActivityContext';
import {
  ResponsiveContainer,
  ComposedChart,
  Area,
  Line,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from 'recharts';

export const TimelineChart: React.FC = () => {
  const { data, setHoveredIndex } = useActivity();
  const lastUpdate = useRef<number>(0);

  if (!data || data.attributes.length === 0) return null;

  // Recharts用のデータソースを作成
  const chartData = data.attributes.map((p, idx) => ({
    index: idx,
    elapsed: formatTime(p.elapsedSec),
    altitude: Math.round(p.coordinate[2] * 10) / 10,
    power: p.power,
    heartRate: p.heartRate,
    slope: Math.round(p.slope * 10) / 10,
    isTunnel: p.isTunnel,
  }));

  // 秒数を MM:SS または HH:MM:SS に変換するヘルパー
  function formatTime(totalSec: number): string {
    const hrs = Math.floor(totalSec / 3600);
    const mins = Math.floor((totalSec % 3600) / 60);
    const secs = totalSec % 60;
    
    const pad = (n: number) => n.toString().padStart(2, '0');
    
    if (hrs > 0) {
      return `${pad(hrs)}:${pad(mins)}:${pad(secs)}`;
    }
    return `${pad(mins)}:${pad(secs)}`;
  }

  // ホバーイベントの間引き（スロットリング）処理
  const handleMouseMove = (state: any) => {
    if (state && state.activeTooltipIndex !== undefined && state.activeTooltipIndex !== null) {
      const idx = state.activeTooltipIndex;
      const now = performance.now();
      
      // 35ms スロットル (秒間およそ30回以下の状態更新に制限し、3D地図描画への負荷を軽減)
      if (now - lastUpdate.current > 35) {
        setHoveredIndex(idx);
        lastUpdate.current = now;
      }
    }
  };

  const handleMouseLeave = () => {
    setHoveredIndex(null);
  };

  // カスタムツールチップ
  const CustomTooltip = ({ active, payload }: any) => {
    if (active && payload && payload.length) {
      const p = payload[0].payload;
      return (
        <div className="chart-tooltip">
          <div className="tooltip-header">
            <span>経過: {p.elapsed}</span>
            {p.isTunnel && (
              <span className="tooltip-badge-tunnel">
                トンネル
              </span>
            )}
          </div>
          <div className="tooltip-row">
            <span className="tooltip-label">標高 (DEM):</span>
            <span className="tooltip-value" style={{ color: '#10b981' }}>{p.altitude} m</span>
          </div>
          <div className="tooltip-row">
            <span className="tooltip-label">パワー:</span>
            <span className="tooltip-value" style={{ color: '#eab308' }}>{p.power} W</span>
          </div>
          <div className="tooltip-row">
            <span className="tooltip-label">斜度:</span>
            <span className="tooltip-value" style={{ color: p.slope > 0 ? '#ef4444' : '#3b82f6' }}>
              {p.slope} %
            </span>
          </div>
          <div className="tooltip-row">
            <span className="tooltip-label">心拍数:</span>
            <span className="tooltip-value" style={{ color: '#f43f5e' }}>{p.heartRate} bpm</span>
          </div>
        </div>
      );
    }
    return null;
  };

  return (
    <div className="chart-card">
      <div className="chart-header">
        <span>アクティビティ・タイムライン</span>
        <div className="chart-legend-list">
          <div className="chart-legend-item">
            <span className="chart-legend-color-bar" style={{ backgroundColor: '#10b981' }} />
            <span>標高</span>
          </div>
          <div className="chart-legend-item">
            <span className="chart-legend-color-bar" style={{ backgroundColor: '#eab308' }} />
            <span>パワー</span>
          </div>
          <div className="chart-legend-item">
            <span className="chart-legend-color-bar" style={{ backgroundColor: '#f43f5e' }} />
            <span>心拍数</span>
          </div>
        </div>
      </div>
      
      <div className="chart-plot-area">
        <ResponsiveContainer width="100%" height="100%">
          <ComposedChart
            data={chartData}
            onMouseMove={handleMouseMove}
            onMouseLeave={handleMouseLeave}
          >
            <defs>
              <linearGradient id="colorAlt" x1="0" y1="0" x2="0" y2="1">
                <stop offset="5%" stopColor="#10b981" stopOpacity={0.25} />
                <stop offset="95%" stopColor="#10b981" stopOpacity={0} />
              </linearGradient>
            </defs>
            <CartesianGrid stroke="#1e293b" strokeDasharray="3 3" vertical={false} />
            <XAxis
              dataKey="elapsed"
              stroke="#64748b"
              fontSize={10}
              tickLine={false}
              axisLine={false}
              dy={8}
            />
            
            {/* 左Y軸: 標高用 */}
            <YAxis
              yAxisId="left"
              stroke="#10b981"
              fontSize={10}
              tickLine={false}
              axisLine={false}
              domain={['dataMin - 10', 'dataMax + 10']}
              dx={-8}
            />
            
            {/* 右Y軸: パワー/心拍数用 */}
            <YAxis
              yAxisId="right"
              orientation="right"
              stroke="#eab308"
              fontSize={10}
              tickLine={false}
              axisLine={false}
              dx={8}
            />
            
            <Tooltip
              content={<CustomTooltip />}
              shared={true}
            />
            
            {/* 標高 Area */}
            <Area
              yAxisId="left"
              type="monotone"
              dataKey="altitude"
              stroke="#10b981"
              strokeWidth={1.5}
              fillOpacity={1}
              fill="url(#colorAlt)"
            />

            {/* パワー Line */}
            <Line
              yAxisId="right"
              type="monotone"
              dataKey="power"
              stroke="#eab308"
              strokeWidth={1.5}
              dot={false}
              activeDot={{ r: 4 }}
            />

            {/* 心拍数 Line */}
            <Line
              yAxisId="right"
              type="monotone"
              dataKey="heartRate"
              stroke="#f43f5e"
              strokeWidth={1.2}
              dot={false}
              activeDot={{ r: 3 }}
            />
          </ComposedChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
};
