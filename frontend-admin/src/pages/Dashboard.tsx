import React, { useEffect, useState } from 'react';
import DashboardStats from '../components/DashboardStats';
import LiveMap from '../components/LiveMap';
import BusManagementTable from '../components/BusManagementTable';
import { useNavigate } from 'react-router-dom';

interface Stats {
  total_buses: number;
  active_buses: number;
  total_trips: number;
}

const Dashboard: React.FC = () => {
  const [stats, setStats] = useState<Stats>({ total_buses: 0, active_buses: 0, total_trips: 0 });
  const [loading, setLoading] = useState(true);
  const navigate = useNavigate();

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const token = localStorage.getItem('token');
        const res = await fetch('/api/admin/stats', {
          headers: {
            'Authorization': `Bearer ${token}`
          }
        });
        
        if (res.status === 401) {
          navigate('/login');
          return;
        }

        const data = await res.json();
        if (res.ok) {
          setStats(data);
        }
      } catch (err) {
        console.error("Failed to fetch stats", err);
      } finally {
        setLoading(false);
      }
    };

    fetchStats();
  }, [navigate]);

  if (loading) {
    return (
      <div className="flex h-full items-center justify-center">
        <div className="w-8 h-8 border-4 border-slate-700 border-t-primary rounded-full animate-spin" />
      </div>
    );
  }

  return (
    <div className="pb-12 animate-in fade-in duration-500">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-white mb-2 tracking-tight">Overview</h1>
        <p className="text-slate-400">Monitor your fleet's real-time performance and status.</p>
      </div>

      <DashboardStats stats={stats} />

      <div className="mt-8 grid grid-cols-1 xl:grid-cols-3 gap-8 relative z-0">
        <div className="xl:col-span-2">
          <div className="mb-4 flex justify-between items-end">
            <div>
              <h2 className="text-xl font-bold">Live Fleet Map</h2>
              <p className="text-sm text-slate-400">Current positions of active buses</p>
            </div>
            <div className="flex gap-2">
              <span className="flex items-center gap-2 text-xs text-slate-300 bg-slate-800/50 px-3 py-1.5 rounded-lg border border-slate-700">
                <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
                Live updating
              </span>
            </div>
          </div>
          <LiveMap buses={[]} />
        </div>

        <div className="xl:col-span-1 flex flex-col justify-end">
          <div className="glass-panel p-6 h-[400px] flex flex-col">
            <h3 className="text-lg font-bold mb-4">System Alerts</h3>
            <div className="flex-1 flex items-center justify-center text-slate-500 text-sm">
              No active alerts today
            </div>
          </div>
        </div>
      </div>

      <BusManagementTable />
    </div>
  );
};

export default Dashboard;
