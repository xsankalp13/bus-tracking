import React, { useEffect } from 'react';
import { Outlet, useNavigate } from 'react-router-dom';
import Sidebar from './Sidebar';

const Layout: React.FC = () => {
  const navigate = useNavigate();

  useEffect(() => {
    // Simple auth check
    const token = localStorage.getItem('token');
    if (!token) {
      navigate('/login');
    }
  }, [navigate]);

  return (
    <div className="flex min-h-screen bg-background relative overflow-hidden text-slate-100">
      <Sidebar />
      <main className="flex-1 overflow-y-auto p-8 relative z-10">
        <Outlet />
      </main>
    </div>
  );
};

export default Layout;
