import type { Metadata } from 'next';
import { UserProvider } from '@/lib/user-context';
import './globals.css';

export const metadata: Metadata = {
  title: 'SynchroDev — Internal Developer Workspace',
  description: 'Centralized dev team workspace + admin command centre.',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body>
        <UserProvider>{children}</UserProvider>
      </body>
    </html>
  );
}
