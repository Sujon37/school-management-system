import { useEffect, useState } from 'react';
import api from '../../api/axios';
import Modal from '../../components/ui/Modal';
import { Plus, Edit2, Trash2 } from 'lucide-react';

export default function ManageTeachers() {
  const [teachers, setTeachers] = useState([]);
  const [teacherUsers, setTeacherUsers] = useState([]);
  const [loading, setLoading] = useState(true);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [form, setForm] = useState({
    user_id: '', employee_number: '', gender: '', address: '', hire_date: '',
  });
  const [error, setError] = useState('');

  const fetchData = async () => {
    try {
      const [tRes, uRes] = await Promise.all([api.get('/teachers'), api.get('/users')]);
      const tList = tRes.data || [];
      setTeachers(tList);
      const linkedUserIds = new Set(tList.map((t) => t.user_id));
      setTeacherUsers((uRes.data || []).filter((u) => u.role === 'teacher' && !linkedUserIds.has(u.id)));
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
    setEditing(null);
    setForm({
      user_id: teacherUsers[0]?.id || '',
      employee_number: '',
      gender: '',
      address: '',
      hire_date: new Date().toISOString().split('T')[0],
    });
    setError('');
    setModalOpen(true);
  };

  const openEdit = (t) => {
    setEditing(t);
    setForm({
      user_id: t.user_id,
      employee_number: t.employee_number || '',
      gender: t.gender || '',
      address: t.address || '',
      hire_date: t.hire_date ? t.hire_date.split('T')[0] : '',
    });
    setError('');
    setModalOpen(true);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    try {
      if (editing) {
        await api.put(`/teachers/${editing.id}`, {
          gender: form.gender,
          address: form.address,
          hire_date: form.hire_date,
        });
      } else {
        await api.post('/teachers', {
          user_id: form.user_id,
          employee_number: form.employee_number,
          gender: form.gender,
          address: form.address,
          hire_date: form.hire_date,
        });
      }
      setModalOpen(false);
      fetchData();
    } catch (err) {
      setError(err.response?.data?.error || 'Operation failed');
    }
  };

  const handleDelete = async (id) => {
    if (!confirm('Delete this teacher profile?')) return;
    try {
      await api.delete(`/teachers/${id}`);
      fetchData();
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete teacher');
    }
  };

  return (
    <div>
      <div className="flex items-center justify-between mb-6">
        <div>
          <h1 className="text-2xl font-bold text-slate-800">Manage Teachers</h1>
          <p className="text-sm text-slate-500">Link teacher user accounts to employee profiles</p>
        </div>
        <button
          onClick={openCreate}
          className="bg-indigo-600 hover:bg-indigo-700 text-white px-4 py-2 rounded-lg text-sm font-medium flex items-center gap-2 cursor-pointer"
        >
          <Plus className="w-4 h-4" /> Add Teacher Profile
        </button>
      </div>

      <div className="bg-white rounded-xl border border-slate-200 shadow-xs overflow-hidden">
        <table className="w-full text-left border-collapse">
          <thead className="bg-slate-50 border-b border-slate-200 text-xs font-semibold uppercase text-slate-500">
            <tr>
              <th className="py-3.5 px-6">Emp #</th>
              <th className="py-3.5 px-6">Name</th>
              <th className="py-3.5 px-6">Email</th>
              <th className="py-3.5 px-6">Hire Date</th>
              <th className="py-3.5 px-6 text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-200 text-sm">
            {loading ? (
              <tr><td colSpan="5" className="py-6 text-center text-slate-500">Loading...</td></tr>
            ) : teachers.map((t) => (
              <tr key={t.id} className="hover:bg-slate-50">
                <td className="py-3.5 px-6 font-mono text-xs text-slate-700">{t.employee_number}</td>
                <td className="py-3.5 px-6 font-medium text-slate-800">{t.name}</td>
                <td className="py-3.5 px-6 text-slate-600">{t.email}</td>
                <td className="py-3.5 px-6 text-slate-600">{t.hire_date?.split('T')[0]}</td>
                <td className="py-3.5 px-6 text-right space-x-2">
                  <button onClick={() => openEdit(t)} className="p-1.5 text-indigo-600 hover:bg-indigo-50 rounded-lg cursor-pointer">
                    <Edit2 className="w-4 h-4" />
                  </button>
                  <button onClick={() => handleDelete(t.id)} className="p-1.5 text-rose-600 hover:bg-rose-50 rounded-lg cursor-pointer">
                    <Trash2 className="w-4 h-4" />
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <Modal isOpen={modalOpen} onClose={() => setModalOpen(false)} title={editing ? 'Edit Teacher Profile' : 'Create Teacher Profile'}>
        {error && <div className="mb-4 p-3 rounded-lg bg-red-50 text-red-700 text-sm">{error}</div>}
        <form onSubmit={handleSubmit} className="space-y-4">
          {!editing && (
            <>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Teacher User Account</label>
                <select
                  required
                  value={form.user_id}
                  onChange={(e) => setForm({ ...form, user_id: e.target.value })}
                  className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
                >
                  <option value="">Select unlinked teacher user</option>
                  {teacherUsers.map((u) => (
                    <option key={u.id} value={u.id}>{u.name} ({u.email})</option>
                  ))}
                </select>
              </div>
              <div>
                <label className="block text-sm font-medium text-slate-700 mb-1">Employee Number</label>
                <input
                  type="text"
                  required
                  placeholder="e.g. EMP-2026-01"
                  value={form.employee_number}
                  onChange={(e) => setForm({ ...form, employee_number: e.target.value })}
                  className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
                />
              </div>
            </>
          )}
          <div className="grid grid-cols-2 gap-4">
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Gender</label>
              <select
                value={form.gender}
                onChange={(e) => setForm({ ...form, gender: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500 bg-white"
              >
                <option value="">Select</option>
                <option value="Male">Male</option>
                <option value="Female">Female</option>
              </select>
            </div>
            <div>
              <label className="block text-sm font-medium text-slate-700 mb-1">Hire Date</label>
              <input
                type="date"
                required
                value={form.hire_date}
                onChange={(e) => setForm({ ...form, hire_date: e.target.value })}
                className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
              />
            </div>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Address</label>
            <input
              type="text"
              value={form.address}
              onChange={(e) => setForm({ ...form, address: e.target.value })}
              className="w-full px-3.5 py-2 border border-slate-300 rounded-lg outline-none focus:ring-2 focus:ring-indigo-500"
            />
          </div>
          <div className="flex justify-end gap-3 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="px-4 py-2 text-sm text-slate-600 hover:bg-slate-100 rounded-lg cursor-pointer">Cancel</button>
            <button type="submit" className="px-4 py-2 text-sm bg-indigo-600 hover:bg-indigo-700 text-white rounded-lg font-medium cursor-pointer">
              {editing ? 'Save Changes' : 'Create Profile'}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
}