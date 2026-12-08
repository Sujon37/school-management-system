import { useEffect, useState } from 'react';
import api from '../../api/axios';

export default function TeacherClasses() {
  const [assignments, setAssignments] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/teacher/assignments')
      .then((res) => setAssignments(res.data || []))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">My Assigned Classes</h1>
        <p className="text-sm text-slate-500">Subjects and classes assigned to your profile</p>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Class</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Subject Code</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : assignments.length === 0 ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">No classes assigned yet.</td></tr>
            ) : assignments.map((a) => (
              <tr key={`${a.class_id}-${a.subject_id}`} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-medium text-slate-800">{a.class_name}</td>
                <td className="py-3.5 px-6 text-slate-700">{a.subject_name}</td>
                <td className="py-3.5 px-6 font-mono text-xs text-indigo-600">{a.subject_code}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}