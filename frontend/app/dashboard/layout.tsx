import AuthGate from '@/components/AuthGate';
import Sidebar from '@/components/Sidebar';

export default function DevLayout({ children }: { children: React.ReactNode }) {
  return (
    <AuthGate>
      <div className="flex min-h-screen bg-slate-950">
        <Sidebar panel="developer" />
        <div className="flex flex-1 flex-col">{children}</div>
      </div>
    </AuthGate>
  );
}
