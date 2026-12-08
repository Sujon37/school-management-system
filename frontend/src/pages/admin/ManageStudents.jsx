import { useEffect, useState } from 'react';
import api from '../../api/axios';
import Modal from '../../components/ui/Modal';
import { Plus, Edit2, Trash2 } from 'lucide-react';

export default function ManageStudents() {
  const [students, setStudents] = useState([]);
  const [studentUsers, setStudentUsers] = useState([]);
  const [classes, setClasses] = useState([]);
  const [sections, setSections] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({
    user_id: '', admission_number: '', class_id: '', section_id: '', admission_date: '', guardian_phone: '',
  });
  const [error, setError] = useState('');

  const fetchData = async () => {
    try {
      const [sRes, uRes, cRes, secRes] = await Promise.all([
        api.get('/students'),
        api.get('/users'),
        api.get('/classes'),
        api.get('/sections'),
      ]);
      const sList = sRes.data || [];
      setStudents(sList);
      setClasses(cRes.data || []);
      setSections(secRes.data || []);
      const linkedIds = new Set(sList.map((s) => s.user_id));
      setStudentUsers((uRes.data || []).filter((u) => u.role === 'student' && !linkedIds.has(u.id)));
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchData();
  }, []);

  const filteredSections = sections.filter((sec) => sec.class_id === form.class_id);

  const openCreate = () => {
    const defaultClassId = classes[0]?.id || '';
    const defaultSecId = sections.find((s) => s.class_id === defaultClassId)?.id || '';
    setEditing(null);
    setForm({
      user_id: studentUsers[0]?.id || '',
      admission_number: '',
      class_id: defaultClassId,
      section_id: defaultSecId,
      admission_date: new Date().toISOString().split('T')[0],
      guardian_phone: '',
    });
    setError('');
    setModalOpen(true);
  };

  const openEdit = (st) => {
    setEditing(st);
    setForm({
      user_id: st.user_id,
      admission_number: st.admission_number || '',
      class_id: st.class_id || classes[0]?.id || '',
      section_id: st.section_id || '',
      admission_date: st.admission_date ? st.admission_date.split('T')[0] : '',
      guardian_phone: st.guardian_phone || '',
    });
    setError('');
    setModalOpen(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      if (editing) {
        await api.put(`/students/${editing.id}`, {
          section_id: form.section_id || null,
          admission_date: form.admission_date,
          guardian_phone: form.guardian_phone,
        });
      } else {
        await api.post('/students', {
          user_id: form.user_id,
          admission_number: form.admission_number,
          section_id: form.section_id || null,
          admission_date: form.admission_date,
          guardian_phone: form.guardian_phone,
        });
      }
      setModalOpen(false);
      fetchData();
    } catch (err) {
      setError(err.response?.data?.error || 'Operation failed');
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Delete this student profile?')) return;
    try {
      await api.delete(`/students/${id}`);
      fetchData();
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete student');
    }
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-slate-800">Manage Students</h1>
          <p className="text-sm text-slate-500">Enroll students into classes and sections</p>
        </div>
        <button
          onClick={openCreate}
          className="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg text-sm font-medium flex items-center gap-2 cursor-pointer"
        >
          <Plus className="w-4 h-4" /> Enroll Student
        </button>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Admission #</th>
              <th className="py-3.5 px-6">Student Name</th>
              <th className="py-3.5 px-6">Class / Section</th>
              <th className="py-3.5 px-6">Guardian Phone</th>
              <th className="py-3.5 px-6 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="5" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : students.map((st) => (
              <tr key={st.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-mono text-xs text-slate-700">{st.admission_number}</td>
                <td className="py-3.5 px-6 font-medium text-slate-800">{st.name}</td>
                <td className="py-3.5 px-6 text-slate-600">
                  {st.class_name ? `${st.class_name} - ${st.section_name}` : 'Unassigned'}
                </td>
                <td className="py-3.5 px-6 text-slate-600">{st.guardian_phone || '-'}</td>
                <td className="py-3.5 px-6 text-right space-x-2">
                  <button onClick={() => openEdit(st)} className="p-1.5 text-indigo-600 hover:bg-indigo-50 rounded-lg cursor-pointer">
                    <Edit2 className="w-4 h-4" />
                  </button>
                  <button onClick={() => handleDelete(st.id)} className="p-1.5 text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer">
                    <Trash2 className="w-4 h-4" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal isOpen={modalOpen} onClose={() => setModalOpen(false)} title={editing ? 'Edit Student Enrollment' : 'Enroll New Student'}>
        {error && <div className="mb-4 p-3 rounded-lg bg-red-50 text-red-700 text-sm">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          {!editing && (
            <>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Student User Account</label>
                <select
                  required
                  value={form.user_id}
                  onChange={(e) => setForm({ ...form, user_id: e.target.value })}
                  className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
                >
                  <option value="">Select unlinked student user</option>
                  {studentUsers.map((u) => (
                    <option key={u.id} value={u.id}>{u.name} ({u.email})</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Admission Number</label>
                <input
                  type="text"
                  required
                  placeholder="ADM-2026-001"
                  value={form.admission_number}
                  onChange={(e) => setForm({ ...form, admission_number: e.target.value })}
                  className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
                />
              </div>
            </>
          )}
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Class</label>
              <select
                required
                value={form.class_id}
                onChange={(e) => {
                  const cid = e.target.value;
                  const firstSec = sections.find((s) => s.class_id === cid)?.id || '';
                  setForm({ ...form, class_id: cid, section_id: firstSec });
                }}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
              >
                <option value="">Select Class</option>
                {classes.map((c) => <option key={c.id} value={c.id}>{c.name}</option>)}
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Section</label>
              <select
                required
                value={form.section_id}
                onChange={(e) => setForm({ ...form, section_id: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
              >
                <option value="">Select Section</option>
                {filteredSections.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
              </select>
            </div>
          </div>
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Admission Date</label>
              <input
                type="date"
                required
                value={form.admission_date}
                onChange={(e) => setForm({ ...form, admission_date: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Guardian Phone</label>
              <input
                type="text"
                value={form.guardian_phone}
                onChange={(e) => setForm({ ...form, guardian_phone: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="px-4 py-2 text-sm text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">Cancel</button>
            <button type="submit" className="px-4 py-2 text-sm bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium cursor-pointer">
              {editing ? 'Save Changes' : 'Enroll Student'}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
}