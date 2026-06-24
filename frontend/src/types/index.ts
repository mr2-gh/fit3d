export interface ProcessedPoint {
  coordinate: [number, number, number]; // [lng, lat, alt]
  slope: number;
  power: number;
  heartRate: number;
  isTunnel: boolean;
  elapsedSec: number;
}

export interface FinalOutput {
  geometryPath: [number, number, number][];
  attributes: ProcessedPoint[];
}
