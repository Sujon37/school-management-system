import { useEffect, useState } from 'react';
import api from '../../api/axios';
import Modal from '../../components/ui/Modal';
import { Plus, Trash2 } from 'lucide-react';

export default function ManageExams() {
  const [exams, setExams] = useState([]);
  const [classes, setClasses] = useState([]);
  const [assignments, setAssignments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [form, setForm] = useState({
    name: '', class_id: '', subject_id: '', exam_date: '', total_marks: 100,
  });
  const [error, setError] = useState('');

  const fetchData = async () => {
    try {
      const [eRes, cRes, aRes] = await Promise.all([
        api.get('/exams'),
        api.get('/classes'),
        api.get('/class-subjects'),
      ]);
      setExams(eRes.data || []);
      setClasses(cRes.data || []);
      setAssignments(aRes.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const classSubjects = assignments.filter((a) => a.class_id === form.class_id);

  const openCreate = () => {
    const defaultClassId = classes[0]?.id || '';
    const defaultSubId = assignments.find((a) => a.class_id === defaultClassId)?.subject_id || '';
    setForm({
      name: '',
      class_id: defaultClassId,
      subject_id: defaultSubId,
      exam_date: new Date().toISOString().split('T')[0],
      total_marks: 100,
    });
    setError('');
    setModalOpen(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      await api.post('/exams', {
        name: form.name,
        class_id: form.class_id,
        subject_id: form.subject_id,
        exam_date: form.exam_date,
        total_marks: Number(form.total_marks),
      });
      setModalOpen(false);
      fetchData();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to schedule exam');
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Delete this exam?')) return;
    try {
      await api.delete(`/exams/${id}`);
      fetchData();
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete exam');
    }
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-slate-800">Manage Exams</h1>
          <p className="text-sm text-slate-500">Schedule exams and define maximum marks</p>
        </div>
        <button
          onClick={openCreate}
          className="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg text-sm font-medium flex items-center gap-2 cursor-pointer"
        >
          <Plus className="w-4 h-4" /> Schedule Exam
        </button>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Exam Name</th>
              <th className="py-3.5 px-6">Class</th>
              <th className="py-3.5 px-6">Subject</th>
              <th className="py-3.5 px-6">Date</th>
              <th className="py-3.5 px-6">Total Marks</th>
              <th className="py-3.5 px-6 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="6" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : exams.map((ex) => (
              <tr key={ex.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-medium text-slate-800">{ex.name}</td>
                <td className="py-3.5 px-6 text-slate-600">{ex.class_name}</td>
                <td className="py-3.5 px-6 text-slate-600">{ex.subject_name}</td>
                <td className="py-3.5 px-6 text-slate-600">{ex.exam_date?.split('T')[0]}</td>
                <td className="py-3.5 px-6 font-semibold text-slate-700">{ex.total_marks}</td>
                <td className="py-3.5 px-6 text-right">
                  <button onClick={() => handleDelete(ex.id)} className="p-1.5 text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer">
                    <Trash2 className="w-4 h-4" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal isOpen={modalOpen} onClose={() => setModalOpen(false)} title="Schedule New Exam">
        {error && <div className="mb-4 p-3 rounded-lg bg-red-50 text-red-700 text-sm">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Exam Title</label>
            <input
              type="text"
              required
              placeholder="e.g. Mid-Term Examination 2026"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Class</label>
              <select
                required
                value={form.class_id}
                onChange={(e) => {
                  const cid = e.target.value;
                  const firstSub = assignments.find((a) => a.class_id === cid)?.subject_id || '';
                  setForm({ ...form, class_id: cid, subject_id: firstSub });
                }}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
              >
                <option value="">Select Class</option>
                {classes.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Assigned Subject</label>
              <select
                required
                value={form.subject_id}
                onChange={(e) => setForm({ ...form, subject_id: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
              >
                <option value="">Select Subject</option>
                {classSubjects.map((s) => (
                  <option key={s.subject_id} value={s.subject_id}>
                    {s.subject_name} ({s.subject_code})
                  </option>
                ))}
              </select>
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Exam Date</label>
              <input
                type="date"
                required
                value={form.exam_date}
                onChange={(e) => setForm({ ...form, exam_date: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Total Marks</label>
              <input
                type="number"
                required
                min="1"
                value={form.total_marks}
                onChange={(e) => setForm({ ...form, total_marks: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="px-4 py-2 text-sm text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">Cancel</button>
            <button type="submit" className="px-4 py-2 text-sm bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium cursor-pointer">Create Exam</button>
          </div>
        </form>
      </Modal>
    </div>
  );
}