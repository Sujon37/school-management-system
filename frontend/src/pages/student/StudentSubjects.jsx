import { useEffect, useState } from 'react';
import api from '../../api/axios';

export default function StudentSubjects() {
  const [subjects, setSubjects] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    api.get('/student/subjects')
      .then((res) => setSubjects(res.data || []))
      .catch((err) => console.error(err))
      .finally(() => setLoading(false));
  }, []);

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">My Subjects</h1>
        <p className="text-sm text-slate-500">Courses and instructors for your class</p>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Code</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Instructor</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : subjects.length === 0 ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">No subjects found.</td></tr>
            ) : subjects.map((s) => (
              <tr key={s.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-mono text-xs text-indigo-600">{s.code}</td>
                <td className="py-3.5 px-6 font-medium text-slate-800">{s.name}</td>
                <td className="py-3.5 px-6 text-slate-600">{s.teacher_name || 'Unassigned'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}