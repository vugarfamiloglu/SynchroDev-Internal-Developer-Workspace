import AuthGate from '@/components/AuthGate';
import Sidebar from '@/components/Sidebar';

export default function AdminLayout({ children }: { children: React.ReactNode }) {
  return (
    <AuthGate requireRole="admin">
      <div className="flex min-h-screen bg-slate-950">
        <Sidebar panel="admin" />
        <div className="flex flex-1 flex-col">{children}</div>
      </div>
    </AuthGate>
  );
}
