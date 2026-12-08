import { useEffect, useState, useCallback } from 'react';
import api from '../../api/axios';
import { CheckCircle2 } from 'lucide-react';

export default function TeacherAttendance() {
  const [assignments, setAssignments] = useState([]);
  const [selectedKey, setSelectedKey] = useState('');
  const [students, setStudents] = useState([]);
  const [date, setDate] = useState(new Date().toISOString().split('T')[0]);
  const [statuses, setStatuses] = useState({});
  const [existingIds, setExistingIds] = useState({});
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');

  useEffect(() => {
    api.get('/teacher/assignments')
      .then((res) => {
        const list = res.data || [];
        setAssignments(list);
        if (list[0]) {
          setSelectedKey(`${list[0].class_id}::${list[0].subject_id}`);
        }
      })
      .catch((err) => console.error(err));
  }, []);

  const [classId, subjectId] = selectedKey ? selectedKey.split('::') : ['', ''];

  const loadRosterAndAttendance = useCallback(async () => {
    if (!classId || !subjectId || !date) return;
    try {
      const [stRes, attRes] = await Promise.all([
        api.get(`/teacher/classes/${classId}/students`),
        api.get('/attendance', {
          params: { class_id: classId, subject_id: subjectId, attendance_date: date },
        }).catch(() => ({ data: [] })),
      ]);

      const stList = stRes.data || [];
      const attList = attRes.data || [];
      setStudents(stList);

      const initialStatuses = {};
      const idsMap = {};
      stList.forEach((st) => {
        initialStatuses[st.id] = 'present';
      });
      attList.forEach((rec) => {
        initialStatuses[rec.student_id] = rec.status;
        idsMap[rec.student_id] = rec.id;
      });

      setStatuses(initialStatuses);
      setExistingIds(idsMap);
    } catch (err) {
      console.error(err);
    }
  }, [classId, subjectId, date]);

  useEffect(() => {
    loadRosterAndAttendance();
  }, [loadRosterAndAttendance]);

  const handleSave = async () => {
    if (!classId || !subjectId) return;
    setSaving(true);
    setMessage('');
    try {
      await Promise.all(
        students.map((st) => {
          const status = statuses[st.id] || 'present';
          const recordId = existingIds[st.id];
          if (recordId) {
            return api.patch(`/attendance/${recordId}`, { status });
          }
          return api.post('/attendance', {
            student_id: st.id,
            class_id: classId,
            subject_id: subjectId,
            attendance_date: date,
            status,
          });
        })
      );
      await loadRosterAndAttendance();
      setMessage('Attendance saved successfully!');
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to save attendance');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Daily Attendance</h1>
        <p className="text-sm text-slate-500">Select your assigned class & subject and date</p>
      </div>

      <div className="bg-white p-5 rounded-xl border border-slate-200 mb-6 grid grid-cols-1 md:grid-cols-2 gap-4">
        <div>
          <label className="block text-xs font-semibold uppercase text-slate-500 mb-1">Class & Subject</label>
          <select
            value={selectedKey}
            onChange={(e) => setSelectedKey(e.target.value)}
            className="w-full px-3.5 py-2 border border-slate-300 rounded-lg bg-white"
          >
            {assignments.map((a) => (
              <option key={`${a.class_id}::${a.subject_id}`} value={`${a.class_id}::${a.subject_id}`}>
                {a.class_name} — {a.subject_name} ({a.subject_code})
              </option>
            ))}
          </select>
        </div>
        <div>
          <label className="block text-xs font-semibold uppercase text-slate-500 mb-1">Date</label>
          <input
            type="date"
            value={date}
            onChange={(e) => setDate(e.target.value)}
            className="w-full px-3.5 py-2 border border-slate-300 rounded-lg"
          />
        </div>
      </div>

      {message && (
        <div className="mb-4 p-3.5 rounded-lg bg-emerald-50 border border-emerald-200 text-emerald-700 text-sm flex items-center gap-2">
          <CheckCircle2 className="w-4 h-4" /> {message}
        </div>
      )}

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Admission #</th>
              <th className="py-3.5 px-6">Student Name</th>
              <th className="py-3.5 px-6">Section</th>
              <th className="py-3.5 px-6">Status</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {students.length === 0 ? (
              <tr><td colSpan="4" className="py-6 text-center text-slate-500">No students enrolled in this class.</td></tr>
            ) : students.map((st) => (
              <tr key={st.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-mono text-xs text-slate-700">{st.admission_number}</td>
                <td className="py-3.5 px-6 font-medium text-slate-800">{st.name}</td>
                <td className="py-3.5 px-6 text-slate-600">{st.section_name || '-'}</td>
                <td className="py-3.5 px-6 space-x-2">
                  {['present', 'absent'].map((status) => (
                    <button
                      key={status}
                      type="button"
                      onClick={() => setStatuses({ ...statuses, [st.id]: status })}
                      className={`px-3.5 py-1 rounded-full text-xs font-medium capitalize cursor-pointer transition ${
                        statuses[st.id] === status
                          ? status === 'present'
                            ? 'bg-emerald-600 text-white'
                            : 'bg-rose-600 text-white'
                          : 'bg-slate-100 text-slate-600 hover:bg-slate-200'
                      }`}
                    >
                      {status}
                    </button>
                  ))}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {students.length > 0 && (
        <div className="mt-5 flex justify-end">
          <button
            onClick={handleSave}
            disabled={saving}
            className="bg-indigo-600 hover:bg-indigo-700 disabled:bg-indigo-400 text-white px-6 py-2.5 rounded-lg text-sm font-semibold cursor-pointer"
          >
            {saving ? 'Saving...' : 'Submit Attendance'}
          </button>
        </div>
      )}
    </div>
  );
}