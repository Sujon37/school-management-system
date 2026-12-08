import { useEffect, useState } from 'react';
import api from '../../api/axios';
import { useAuth } from '../../context/AuthContext';

export default function StudentDashboard() {
  const { user } = useAuth();
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/dashboard/student')
      .then((res) => setStats(res.data))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="text-slate-500">Loading student overview...</div>;

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Welcome back, {stats?.student_name || user?.name}</h1>
        <p className="text-sm text-slate-500">
          {stats?.class_name ? `${stats.class_name} (${stats.section_name})` : 'Academic overview'}
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Enrolled Subjects</p>
          <p className="text-2xl font-bold text-slate-800 mt-1">{stats?.total_subjects ?? 0}</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Attendance Rate</p>
          <p className="text-2xl font-bold text-emerald-600 mt-1">{stats?.attendance?.percentage ?? 0}%</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Average Marks</p>
          <p className="text-2xl font-bold text-indigo-600 mt-1">{stats?.marks?.percentage ?? 0}%</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Upcoming Exams</p>
          <p className="text-2xl font-bold text-amber-600 mt-1">{stats?.upcoming_exams ?? 0}</p>
        </div>
      </div>
    </div>
  );
}