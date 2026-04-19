import React from 'react';
import { Bus, Activity, Route } from 'lucide-react';

interface StatsProps {
  stats: {
    total_buses: number;
    active_buses: number;
    total_trips: number;
  };
}

const DashboardStats: React.FC<StatsProps> = ({ stats }) => {
  return (
    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
      <div className="glass-panel p-6 hover:-translate-y-1 transition-transform duration-300">
        <div className="flex justify-between items-start">
          <div>
            <p className="text-slate-400 font-medium mb-1">Total Fleet</p>
            <h3 className="text-4xl font-bold bg-clip-text text-transparent bg-gradient-to-r from-blue-400 to-cyan-300">
              {stats.total_buses}
            </h3>
          </div>
          <div className="w-12 h-12 bg-blue-500/10 rounded-xl flex items-center justify-center border border-blue-500/20">
            <Bus className="w-6 h-6 text-blue-400" />
          </div>
        </div>
      </div>

      <div className="glass-panel p-6 hover:-translate-y-1 transition-transform duration-300">
        <div className="flex justify-between items-start">
          <div>
            <p className="text-slate-400 font-medium mb-1">Active Now</p>
            <h3 className="text-4xl font-bold bg-clip-text text-transparent bg-gradient-to-r from-emerald-400 to-green-300">
              {stats.active_buses}
            </h3>
          </div>
          <div className="w-12 h-12 bg-emerald-500/10 rounded-xl flex items-center justify-center border border-emerald-500/20">
            <Activity className="w-6 h-6 text-emerald-400" />
          </div>
        </div>
      </div>

      <div className="glass-panel p-6 hover:-translate-y-1 transition-transform duration-300">
        <div className="flex justify-between items-start">
          <div>
            <p className="text-slate-400 font-medium mb-1">Total Trips</p>
            <h3 className="text-4xl font-bold bg-clip-text text-transparent bg-gradient-to-r from-purple-400 to-pink-300">
              {stats.total_trips}
            </h3>
          </div>
          <div className="w-12 h-12 bg-purple-500/10 rounded-xl flex items-center justify-center border border-purple-500/20">
            <Route className="w-6 h-6 text-purple-400" />
          </div>
        </div>
      </div>
    </div>
  );
};

export default DashboardStats;
