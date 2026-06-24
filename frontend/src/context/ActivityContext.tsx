import React, { createContext, useContext, useState, useEffect } from 'react';
import type { FinalOutput } from '../types';

interface ActivityContextType {
  data: FinalOutput | null;
  loading: boolean;
  error: string | null;
  hoveredIndex: number | null;
  setHoveredIndex: (index: number | null) => void;
  exaggeration: number;
  setExaggeration: (val: number) => void;
}

const ActivityContext = createContext<ActivityContextType | undefined>(undefined);

export const ActivityProvider: React.FC<{ children: React.ReactNode }> = ({ children }) => {
  const [data, setData] = useState<FinalOutput | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  const [hoveredIndex, setHoveredIndex] = useState<number | null>(null);
  const [exaggeration, setExaggeration] = useState<number>(1.5); // デフォルト1.5倍

  useEffect(() => {
    fetch('/api/data')
      .then((res) => {
        if (!res.ok) {
          throw new Error(`データの取得に失敗しました: ${res.statusText}`);
        }
        return res.json();
      })
      .then((parsedData: FinalOutput) => {
        setData(parsedData);
        setLoading(false);
      })
      .catch((err) => {
        console.error(err);
        setError(err.message || 'データのフェッチ中にエラーが発生しました');
        setLoading(false);
      });
  }, []);

  return (
    <ActivityContext.Provider
      value={{
        data,
        loading,
        error,
        hoveredIndex,
        setHoveredIndex,
        exaggeration,
        setExaggeration,
      }}
    >
      {children}
    </ActivityContext.Provider>
  );
};

export const useActivity = () => {
  const context = useContext(ActivityContext);
  if (context === undefined) {
    throw new Error('useActivity must be used within an ActivityProvider');
  }
  return context;
};
