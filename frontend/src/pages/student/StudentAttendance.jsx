import { useEffect, useState } from 'react';
import api from '../../api/axios';

export default function StudentAttendance() {
  const [data, setData] = useState({ summary: null, records: [] });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/student/attendance')
      .then((res) => setData(res.data || { summary: null, records: [] }))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Attendance Record</h1>
        <p className="text-sm text-slate-500">
          Present: {data.summary?.present ?? 0} / {data.summary?.total_classes ?? 0} ({data.summary?.percentage ?? 0}%)
        </p>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Date</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : (data.records || []).length === 0 ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">No attendance records found.</td></tr>
            ) : data.records.map((r) => (
              <tr key={r.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-medium text-slate-800">{r.attendance_date}</td>
                <td className="py-3.5 px-6 text-slate-600">{r.subject_name} ({r.subject_code})</td>
                <td className="py-3.5 px-6">
                  <span className={`px-2.5 py-1 rounded-full text-xs font-medium capitalize ${
                    r.status === 'present'
                      ? 'bg-emerald-50 text-emerald-700'
                      : 'bg-rose-50 text-rose-700'
                  }`}>
                    {r.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}