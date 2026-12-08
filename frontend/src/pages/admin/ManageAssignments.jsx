import { useEffect, useState } from 'react';
import api from '../../api/axios';
import Modal from '../../components/ui/Modal';
import { Plus, Trash2 } from 'lucide-react';

export default function ManageAssignments() {
  const [assignments, setAssignments] = useState([]);
  const [classes, setClasses] = useState([]);
  const [subjects, setSubjects] = useState([]);
  const [teachers, setTeachers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [form, setForm] = useState({ class_id: '', subject_id: '', teacher_id: '' });
  const [error, setError] = useState('');

  const fetchData = async () => {
    try {
      const [aRes, cRes, sRes, tRes] = await Promise.all([
        api.get('/class-subjects'),
        api.get('/classes'),
        api.get('/subjects'),
        api.get('/teachers'),
      ]);
      setAssignments(aRes.data || []);
      setClasses(cRes.data || []);
      setSubjects(sRes.data || []);
      setTeachers(tRes.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const openCreate = () => {
    setForm({
      class_id: classes[0]?.id || '',
      subject_id: subjects[0]?.id || '',
      teacher_id: teachers[0]?.id || '',
    });
    setError('');
    setModalOpen(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      await api.post('/class-subjects', {
        class_id: form.class_id,
        subject_id: form.subject_id,
        teacher_id: form.teacher_id || null,
      });
      setModalOpen(false);
      fetchData();
    } catch (err) {
      setError(err.response?.data?.error || 'Assignment failed');
    }
  };

  const handleDelete = async (classId, subjectId) => {
    if (!confirm('Remove this subject assignment?')) return;
    try {
      await api.delete(`/classes/${classId}/subjects/${subjectId}`);
      fetchData();
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to remove assignment');
    }
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-slate-800">Subject Assignments</h1>
          <p className="text-sm text-slate-500">Assign subjects and teachers to classes</p>
        </div>
        <button
          onClick={openCreate}
          className="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg text-sm font-medium flex items-center gap-2 cursor-pointer"
        >
          <Plus className="w-4 h-4" /> Assign Subject
        </button>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Class</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Assigned Teacher</th>
              <th className="py-3.5 px-6 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="4" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : assignments.map((a) => (
              <tr key={`${a.class_id}-${a.subject_id}`} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-medium text-slate-800">{a.class_name}</td>
                <td className="py-3.5 px-6 text-slate-600">{a.subject_name} ({a.subject_code})</td>
                <td className="py-3.5 px-6 text-slate-700">{a.teacher_name || 'Unassigned'}</td>
                <td className="py-3.5 px-6 text-right">
                  <button
                    onClick={() => handleDelete(a.class_id, a.subject_id)}
                    className="p-1.5 text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer"
                  >
                    <Trash2 className="w-4 h-4" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal isOpen={modalOpen} onClose={() => setModalOpen(false)} title="Assign Subject & Teacher">
        {error && <div className="mb-4 p-3 rounded-lg bg-red-50 text-red-700 text-sm">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Class</label>
            <select
              required
              value={form.class_id}
              onChange={(e) => setForm({ ...form, class_id: e.target.value })}
              className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
            >
              {classes.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Subject</label>
            <select
              required
              value={form.subject_id}
              onChange={(e) => setForm({ ...form, subject_id: e.target.value })}
              className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
            >
              {subjects.map((s) => <option key={s.id} value={s.id}>{s.name} ({s.code})</option>)}
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Teacher</label>
            <select
              required
              value={form.teacher_id}
              onChange={(e) => setForm({ ...form, teacher_id: e.target.value })}
              className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
            >
              <option value="">Select Teacher</option>
              {teachers.map((t) => <option key={t.id} value={t.id}>{t.name} ({t.employee_number})</option>)}
            </select>
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="px-4 py-2 text-sm text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">Cancel</button>
            <button type="submit" className="px-4 py-2 text-sm bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium cursor-pointer">Assign</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}