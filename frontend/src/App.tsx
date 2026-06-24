import React from 'react';
import { ActivityProvider, useActivity } from './context/ActivityContext';
import { Map3D } from './features/map3d/Map3D';
import { TimelineChart } from './features/chart/TimelineChart';
import { Activity, Clock, Award, Compass, Zap } from 'lucide-react';

const Dashboard: React.FC = () => {
  const { data, loading, error, exaggeration, setExaggeration } = useActivity();

  if (loading) {
    return (
      <div className="loading-screen">
        <div className="spinner-wrapper">
          <div className="spinner"></div>
          <div className="spinner-text">FIT3D</div>
        </div>
        <p className="loading-text">FITデータを解析中 & 標高・トンネル補正を適用中...</p>
      </div>
    );
  }

  if (error) {
    return (
      <div className="error-screen">
        <div className="error-card">
          <h2 className="error-title">解析エラー</h2>
          <p className="error-message">{error}</p>
          <button 
            onClick={() => window.location.reload()} 
            className="btn-retry"
          >
            再読み込み
          </button>
        </div>
      </div>
    );
  }

  if (!data || data.attributes.length === 0) return null;

  const points = data.attributes;
  const totalPoints = points.length;

  // 1. 走行距離 (km) を緯度経度からフロントで算出
  let totalDistanceM = 0;
  function getDistance(coord1: [number, number, number], coord2: [number, number, number]): number {
    const R = 6371000;
    const lat1 = (coord1[1] * Math.PI) / 180;
    const lat2 = (coord2[1] * Math.PI) / 180;
    const dLat = lat2 - lat1;
    const dLon = ((coord2[0] - coord1[0]) * Math.PI) / 180;
    const a =
      Math.sin(dLat / 2) * Math.sin(dLat / 2) +
      Math.cos(lat1) * Math.cos(lat2) * Math.sin(dLon / 2) * Math.sin(dLon / 2);
    const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
    return R * c;
  }

  for (let i = 0; i < totalPoints - 1; i++) {
    totalDistanceM += getDistance(points[i].coordinate, points[i + 1].coordinate);
  }
  const distanceKm = (totalDistanceM / 1000).toFixed(1);

  // 2. 獲得標高 (m) の算出
  let elevationGain = 0;
  for (let i = 1; i < totalPoints; i++) {
    const diff = points[i].coordinate[2] - points[i - 1].coordinate[2];
    if (diff > 0) {
      elevationGain += diff;
    }
  }

  // 3. パワー統計
  const powers = points.map((p) => p.power).filter((p) => p > 0);
  const avgPower =
    powers.length > 0
      ? Math.round(powers.reduce((a, b) => a + b, 0) / powers.length)
      : 0;
  const maxPower = totalPoints > 0 ? Math.max(...points.map((p) => p.power)) : 0;

  // 4. 最大斜度 (%)
  const maxSlope = totalPoints > 0 ? Math.max(...points.map((p) => p.slope)) : 0;

  // 5. 走行時間
  const totalSec = points[totalPoints - 1].elapsedSec - points[0].elapsedSec;
  const formatDuration = (sec: number) => {
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    const s = sec % 60;
    return h > 0 ? `${h}時間${m}分` : `${m}分${s}秒`;
  };

  return (
    <div className="dashboard-layout">
      {/* ヘッダー */}
      <header className="app-header">
        <div className="logo-section">
          <div className="logo-icon-wrapper">
            <Activity size={20} />
          </div>
          <div className="logo-text-group">
            <h1 className="logo-title">Fit3D Visualizer</h1>
            <span className="logo-subtitle">3D Space Activity Mapper</span>
          </div>
        </div>

        {/* 高度誇張コントロール */}
        <div className="exaggeration-control">
          <span className="exaggeration-label">高度スケール</span>
          <div className="exaggeration-btn-group">
            {[1.0, 1.5, 2.0, 3.0, 5.0].map((val) => (
              <button
                key={val}
                className={`exaggeration-btn ${exaggeration === val ? 'active' : ''}`}
                onClick={() => setExaggeration(val)}
              >
                {val === 1.0 ? '等倍' : `${val}x`}
              </button>
            ))}
          </div>
        </div>

        {/* 統計パネル */}
        <div className="stats-panel">
          <div className="stat-card">
            <Compass size={15} style={{ color: '#10b981' }} />
            <div className="stat-info">
              <span className="stat-label">走行距離</span>
              <span className="stat-val">
                {distanceKm}
                <span className="stat-unit">km</span>
              </span>
            </div>
          </div>

          <div className="stat-card">
            <Clock size={15} style={{ color: '#06b6d4' }} />
            <div className="stat-info">
              <span className="stat-label">走行時間</span>
              <span className="stat-val">{formatDuration(totalSec)}</span>
            </div>
          </div>

          <div className="stat-card">
            <Award size={15} style={{ color: '#14b8a6' }} />
            <div className="stat-info">
              <span className="stat-label">獲得標高</span>
              <span className="stat-val">
                {Math.round(elevationGain)}
                <span className="stat-unit">m</span>
              </span>
            </div>
          </div>

          <div className="stat-card">
            <Zap size={15} style={{ color: '#eab308' }} />
            <div className="stat-info">
              <span className="stat-label">パワー (AVG/MAX)</span>
              <span className="stat-val">
                {avgPower}
                <span className="stat-unit">W</span>
                <span className="stat-unit">/ {maxPower}W</span>
              </span>
            </div>
          </div>

          <div className="stat-card">
            <Award size={15} style={{ color: '#ef4444' }} />
            <div className="stat-info">
              <span className="stat-label">最大斜度</span>
              <span className="stat-val">
                {maxSlope.toFixed(1)}
                <span className="stat-unit">%</span>
              </span>
            </div>
          </div>
        </div>
      </header>

      {/* メインレイアウト */}
      <main className="main-content">
        <div className="map-container-wrapper">
          <Map3D />
        </div>
        <div className="chart-container-wrapper">
          <TimelineChart />
        </div>
      </main>
    </div>
  );
};

const App: React.FC = () => {
  return (
    <ActivityProvider>
      <Dashboard />
    </ActivityProvider>
  );
};

export default App;
