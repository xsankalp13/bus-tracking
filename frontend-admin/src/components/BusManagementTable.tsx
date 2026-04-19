import React from 'react';
import { Bus, MoreVertical } from 'lucide-react';

const BusManagementTable: React.FC = () => {
  // Placeholder data
  const buses = [
    { id: '1', license_plate: 'KA-01-EG-1234', capacity: 40, status: 'active', speed: '45 km/h' },
    { id: '2', license_plate: 'KA-02-MH-8492', capacity: 35, status: 'active', speed: '32 km/h' },
    { id: '3', license_plate: 'KA-05-NJ-1111', capacity: 50, status: 'maintenance', speed: '0 km/h' },
  ];

  return (
    <div className="glass-panel overflow-hidden mt-8">
      <div className="p-6 border-b border-slate-800 flex justify-between items-center">
        <h3 className="text-xl font-bold">Active Fleet</h3>
        <button className="text-sm bg-primary/20 text-primary hover:bg-primary/30 px-4 py-2 rounded-lg transition-colors font-medium">
          View All
        </button>
      </div>
      <div className="overflow-x-auto">
        <table className="w-full text-left border-collapse">
          <thead>
            <tr className="bg-slate-800/30">
              <th className="py-4 px-6 text-slate-400 font-medium text-sm">Bus details</th>
              <th className="py-4 px-6 text-slate-400 font-medium text-sm">Status</th>
              <th className="py-4 px-6 text-slate-400 font-medium text-sm">Capacity</th>
              <th className="py-4 px-6 text-slate-400 font-medium text-sm">Speed</th>
              <th className="py-4 px-6 text-slate-400 font-medium text-sm"></th>
            </tr>
          </thead>
          <tbody>
            {buses.map((bus) => (
              <tr key={bus.id} className="border-b border-slate-800/50 hover:bg-slate-800/20 transition-colors">
                <td className="py-4 px-6 flex items-center gap-3">
                  <div className="w-10 h-10 bg-slate-800 rounded-lg flex items-center justify-center">
                    <Bus className="w-5 h-5 text-slate-300" />
                  </div>
                  <div>
                    <div className="font-semibold">{bus.license_plate}</div>
                    <div className="text-xs text-slate-500">ID: {bus.id}</div>
                  </div>
                </td>
                <td className="py-4 px-6">
                  <span className={`px-3 py-1 rounded-full text-xs font-medium uppercase tracking-wider ${
                    bus.status === 'active' 
                      ? 'bg-emerald-500/10 text-emerald-400 border border-emerald-500/20' 
                      : 'bg-amber-500/10 text-amber-400 border border-amber-500/20'
                  }`}>
                    {bus.status}
                  </span>
                </td>
                <td className="py-4 px-6 text-slate-300">{bus.capacity} seats</td>
                <td className="py-4 px-6 text-slate-300">{bus.speed}</td>
                <td className="py-4 px-6 text-right">
                  <button className="text-slate-500 hover:text-slate-300 transition-colors rounded-lg p-2 hover:bg-slate-800">
                    <MoreVertical className="w-5 h-5" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};

export default BusManagementTable;
