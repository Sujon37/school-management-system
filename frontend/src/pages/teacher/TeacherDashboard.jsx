import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import api from '../../api/axios';
import { BookOpen, UserCheck, FileSpreadsheet } from 'lucide-react';

export default function TeacherDashboard() {
  const [data, setData] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/dashboard/teacher')
      .then((res) => setData(res.data))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="text-slate-500">Loading teacher dashboard...</div>;

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Teacher Dashboard</h1>
        <p className="text-sm text-slate-500">Manage your assigned classes, daily attendance, and exam marks</p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-4 gap-6 mb-8">
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Assigned Classes</p>
          <p className="text-2xl font-bold text-slate-800 mt-1">{data?.assigned_classes ?? 0}</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Assigned Subjects</p>
          <p className="text-2xl font-bold text-slate-800 mt-1">{data?.assigned_subjects ?? 0}</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Total Students</p>
          <p className="text-2xl font-bold text-slate-800 mt-1">{data?.total_students ?? 0}</p>
        </div>
        <div className="bg-white rounded-xl border border-slate-200 p-6 shadow-xs">
          <p className="text-sm text-slate-500">Upcoming Exams</p>
          <p className="text-2xl font-bold text-slate-800 mt-1">{data?.upcoming_exams ?? 0}</p>
        </div>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Link to="/teacher/classes" className="bg-white p-5 rounded-xl border border-slate-200 hover:border-indigo-400 flex items-center gap-4 transition">
          <div className="bg-indigo-100 text-indigo-600 p-3 rounded-lg"><BookOpen className="w-5 h-5" /></div>
          <div>
            <h3 className="font-semibold text-slate-800">My Classes</h3>
            <p className="text-xs text-slate-500">View assigned subjects & rosters</p>
          </div>
        </Link>
        <Link to="/teacher/attendance" className="bg-white p-5 rounded-xl border border-slate-200 hover:border-emerald-400 flex items-center gap-4 transition">
          <div className="bg-emerald-100 text-emerald-600 p-3 rounded-lg"><UserCheck className="w-5 h-5" /></div>
          <div>
            <h3 className="font-semibold text-slate-800">Take Attendance</h3>
            <p className="text-xs text-slate-500">Record daily student attendance</p>
          </div>
        </Link>
        <Link to="/teacher/marks" className="bg-white p-5 rounded-xl border border-slate-200 hover:border-amber-400 flex items-center gap-4 transition">
          <div className="bg-amber-100 text-amber-600 p-3 rounded-lg"><FileSpreadsheet className="w-5 h-5" /></div>
          <div>
            <h3 className="font-semibold text-slate-800">Marks Entry</h3>
            <p className="text-xs text-slate-500">Submit or update exam scores</p>
          </div>
        </Link>
      </div>
    </div>
  );
}