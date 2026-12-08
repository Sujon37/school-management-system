import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../../context/AuthContext';
import {
  LayoutDashboard, Users, BookOpen, Layers, GraduationCap,
  UserCheck, ClipboardList, FileSpreadsheet, LogOut, School
} from 'lucide-react';

const navMenus = {
  admin: [
    { name: 'Dashboard', path: '/admin', icon: LayoutDashboard, end: true },
    { name: 'Users', path: '/admin/users', icon: Users },
    { name: 'Classes', path: '/admin/classes', icon: School },
    { name: 'Sections', path: '/admin/sections', icon: Layers },
    { name: 'Subjects', path: '/admin/subjects', icon: BookOpen },
    { name: 'Teachers', path: '/admin/teachers', icon: UserCheck },
    { name: 'Students', path: '/admin/students', icon: GraduationCap },
    { name: 'Assignments', path: '/admin/assignments', icon: ClipboardList },
    { name: 'Exams', path: '/admin/exams', icon: FileSpreadsheet },
  ],
  teacher: [
    { name: 'Dashboard', path: '/teacher', icon: LayoutDashboard, end: true },
    { name: 'My Classes', path: '/teacher/classes', icon: BookOpen },
    { name: 'Attendance', path: '/teacher/attendance', icon: UserCheck },
    { name: 'Marks Entry', path: '/teacher/marks', icon: FileSpreadsheet },
  ],
  student: [
    { name: 'Dashboard', path: '/student', icon: LayoutDashboard, end: true },
    { name: 'My Subjects', path: '/student/subjects', icon: BookOpen },
    { name: 'Attendance', path: '/student/attendance', icon: UserCheck },
    { name: 'Exam Results', path: '/student/results', icon: FileSpreadsheet },
  ],
};

export default function DashboardLayout() {
  const { user, logout } = useAuth();
  const navigate = useNavigate();
  const menus = navMenus[user?.role] || [];

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  return (
    <div className="min-h-screen flex bg-slate-100">
      <aside className="w-64 bg-slate-900 text-slate-200 flex flex-col shrink-0">
        <div className="h-16 flex items-center gap-3 px-6 border-b border-slate-800">
          <GraduationCap className="w-7 h-7 text-indigo-400" />
          <span className="font-bold text-lg text-white tracking-tight">EduCore SMS</span>
        </div>

        <nav className="flex-1 px-3 py-5 space-y-1 overflow-y-auto">
          {menus.map((item) => {
            const Icon = item.icon;
            return (
              <NavLink
                key={item.path}
                to={item.path}
                end={item.end}
                className={({ isActive }) =>
                  `flex items-center gap-3 px-3.5 py-2.5 rounded-lg text-sm font-medium transition ${
                    isActive
                      ? 'bg-indigo-600 text-white shadow-sm'
                      : 'text-slate-300 hover:bg-slate-800 hover:text-white'
                  }`
                }
              >
                <Icon className="w-4 h-4" />
                {item.name}
              </NavLink>
            );
          })}
        </nav>

        <div className="p-4 border-t border-slate-800">
          <button
            onClick={handleLogout}
            className="w-full flex items-center gap-3 px-3.5 py-2.5 rounded-lg text-sm font-medium text-rose-400 hover:bg-slate-800 transition cursor-pointer"
          >
            <LogOut className="w-4 h-4" />
            Logout
          </button>
        </div>
      </aside>

      <div className="flex-1 flex flex-col min-w-0">
        <header className="h-16 bg-white border-b border-slate-200 px-8 flex items-center justify-between">
          <h2 className="text-sm font-semibold uppercase tracking-wider text-slate-500">
            {user?.role} Portal
          </h2>
          <div className="flex items-center gap-3">
            <div className="text-right">
              <p className="text-sm font-semibold text-slate-800">{user?.name}</p>
              <p className="text-xs text-slate-500">{user?.email}</p>
            </div>
            <div className="w-9 h-9 rounded-full bg-indigo-100 text-indigo-700 font-bold flex items-center justify-center uppercase">
              {user?.name?.[0] || 'U'}
            </div>
          </div>
        </header>

        <main className="flex-1 p-8 overflow-y-auto">
          <Outlet />
        </main>
      </div>
    </div>
  );
}