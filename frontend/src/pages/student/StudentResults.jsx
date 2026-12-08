import { useEffect, useState } from 'react';
import api from '../../api/axios';

export default function StudentResults() {
  const [data, setData] = useState({ summary: null, records: [] });
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/student/marks')
      .then((res) => setData(res.data || { summary: null, records: [] }))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  const getGrade = (obtained, total) => {
    const pct = total > 0 ? (obtained / total) * 100 : 0;
    if (pct >= 80) return 'A+';
    if (pct >= 70) return 'A';
    if (pct >= 60) return 'A-';
    if (pct >= 50) return 'B';
    if (pct >= 40) return 'C';
    if (pct >= 33) return 'D';
    return 'F';
  };

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Exam Results</h1>
        <p className="text-sm text-slate-500">
          Total Obtained: {data.summary?.obtained_marks ?? 0} / {data.summary?.total_marks ?? 0} ({data.summary?.percentage ?? 0}%)
        </p>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Exam</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Marks</th>
              <th className="py-3.5 px-6">Grade</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="4" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : (data.records || []).length === 0 ? (
              <tr><td colSpan="4" className="py-6 text-center text-slate-500">No exam results published yet.</td></tr>
            ) : data.records.map((r) => (
              <tr key={r.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-medium text-slate-800">{r.exam_name}</td>
                <td className="py-3.5 px-6 text-slate-600">{r.subject_name} ({r.subject_code})</td>
                <td className="py-3.5 px-6 font-semibold text-slate-800">
                  {r.marks_obtained} / {r.total_marks}
                </td>
                <td className="py-3.5 px-6">
                  <span className="px-2.5 py-1 rounded-full text-xs font-bold bg-indigo-50 text-indigo-700">
                    {getGrade(r.marks_obtained, r.total_marks)}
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