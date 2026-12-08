import { useEffect, useState } from 'react';
import api from '../../api/axios';
import { GraduationCap, UserCheck, School, BookOpen, Layers, FileSpreadsheet } from 'lucide-react';

export default function AdminDashboard() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/dashboard/admin')
      .then((res) => setStats(res.data))
      .catch((err) => console.error('Failed to load admin stats:', err))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="text-slate-500">Loading dashboard metrics...</div>;

  const cards = [
    { label: 'Total Students', value: stats?.total_students ?? 0, icon: GraduationCap, color: 'bg-indigo-600' },
    { label: 'Total Teachers', value: stats?.total_teachers ?? 0, icon: UserCheck, color: 'bg-emerald-600' },
    { label: 'Total Classes', value: stats?.total_classes ?? 0, icon: School, color: 'bg-amber-600' },
    { label: 'Total Sections', value: stats?.total_sections ?? 0, icon: Layers, color: 'bg-sky-600' },
    { label: 'Total Subjects', value: stats?.total_subjects ?? 0, icon: BookOpen, color: 'bg-purple-600' },
    { label: 'Upcoming Exams', value: stats?.upcoming_exams ?? 0, icon: FileSpreadsheet, color: 'bg-rose-600' },
  ];

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Admin Dashboard</h1>
        <p className="text-sm text-slate-500">Overview of school academics and user accounts</p>
      </div>

      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
        {cards.map((card) => {
          const Icon = card.icon;
          return (
            <div key={card.label} className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs flex items-center gap-4">
              <div className={`${card.color} text-white p-3.5 rounded-xl`}>
                <Icon className="w-6 h-6" />
              </div>
              <div>
                <p className="text-sm font-medium text-slate-500">{card.label}</p>
                <p className="text-2xl font-bold text-slate-800 mt-0.5">{card.value}</p>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}