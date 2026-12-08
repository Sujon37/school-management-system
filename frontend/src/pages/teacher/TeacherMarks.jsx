import { useEffect, useState, useCallback } from 'react';
import api from '../../api/axios';
import { CheckCircle2 } from 'lucide-react';

export default function TeacherMarks() {
  const [exams, setExams] = useState([]);
  const [selectedExamId, setSelectedExamId] = useState('');
  const [students, setStudents] = useState([]);
  const [marksMap, setMarksMap] = useState({});
  const [existingMarkIds, setExistingMarkIds] = useState({});
  const [saving, setSaving] = useState(false);
  const [message, setMessage] = useState('');

  useEffect(() => {
    api.get('/teacher/exams')
      .then((res) => {
        const exList = res.data || [];
        setExams(exList);
        if (exList[0]) setSelectedExamId(exList[0].id);
      })
      .catch((err) => console.error(err));
  }, []);

  const selectedExam = exams.find((e) => e.id === selectedExamId);

  const loadExamMarks = useCallback(async () => {
    if (!selectedExam) return;
    try {
      const [stRes, mRes] = await Promise.all([
        api.get(`/teacher/classes/${selectedExam.class_id}/students`),
        api.get(`/exams/${selectedExam.id}/marks`).catch(() => ({ data: [] })),
      ]);
      setStudents(stRes.data || []);
      const vals = {};
      const ids = {};
      (mRes.data || []).forEach((m) => {
        vals[m.student_id] = m.marks_obtained;
        ids[m.student_id] = m.id;
      });
      setMarksMap(vals);
      setExistingMarkIds(ids);
    } catch (err) {
      console.error(err);
    }
  }, [selectedExam]);

  useEffect(() => {
    loadExamMarks();
  }, [loadExamMarks]);

  const handleSave = async () => {
    if (!selectedExam) return;
    setSaving(true);
    setMessage('');
    try {
      const entries = students.filter((st) => marksMap[st.id] !== undefined && marksMap[st.id] !== '');
      await Promise.all(
        entries.map((st) => {
          const markId = existingMarkIds[st.id];
          if (markId) {
            return api.put(`/marks/${markId}`, {
              marks_obtained: Number(marksMap[st.id]),
            });
          }
          return api.post('/marks', {
            exam_id: selectedExam.id,
            student_id: st.id,
            marks_obtained: Number(marksMap[st.id]),
          });
        })
      );
      await loadExamMarks();
      setMessage('Exam marks saved successfully!');
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to save marks');
    } finally {
      setSaving(false);
    }
  };

  return (
    <div>
      <div className="mb-6">
        <h1 className="text-2xl font-bold text-slate-800">Marks Entry</h1>
        <p className="text-sm text-slate-500">Select an exam and enter or update student marks</p>
      </div>

      <div className="bg-white p-5 rounded-xl border border-slate-200 mb-6 flex flex-col sm:flex-row sm:items-center justify-between gap-4">
        <div className="flex-1">
          <label className="block text-xs font-semibold uppercase text-slate-500 mb-1">Select Exam</label>
          <select
            value={selectedExamId}
            onChange={(e) => setSelectedExamId(e.target.value)}
            className="w-full px-3.5 py-2 border border-slate-300 rounded-lg bg-white"
          >
            {exams.map((ex) => (
              <option key={ex.id} value={ex.id}>
                {ex.name} — {ex.class_name} ({ex.subject_name})
              </option>
            ))}
          </select>
        </div>
        {selectedExam && (
          <div className="text-right">
            <p className="text-xs text-slate-500 uppercase font-semibold">Maximum Marks</p>
            <p className="text-xl font-bold text-indigo-600">{selectedExam.total_marks}</p>
          </div>
        )}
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
              <th className="py-3.5 px-6">Marks Obtained</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {students.length === 0 ? (
              <tr><td colSpan="3" className="py-6 text-center text-slate-500">No students found for this exam class.</td></tr>
            ) : students.map((st) => (
              <tr key={st.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-mono text-xs text-slate-700">{st.admission_number}</td>
                <td className="py-3.5 px-6 font-medium text-slate-800">{st.name}</td>
                <td className="py-3.5 px-6">
                  <input
                    type="number"
                    min="0"
                    max={selectedExam?.total_marks || 100}
                    step="0.5"
                    value={marksMap[st.id] ?? ''}
                    onChange={(e) => setMarksMap({ ...marksMap, [st.id]: e.target.value })}
                    placeholder="0"
                    className="w-28 px-3 py-1.5 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
                  />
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
            {saving ? 'Saving...' : 'Save Marks'}
          </button>
        </div>
      )}
    </div>
  );
}