import React from 'react';
import { queryKeys } from '@/lib/query';
import ReactDOM from 'react-dom/client';
import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom';
import { QueryCache, QueryClient, QueryClientProvider, useQuery, useQueryClient } from '@tanstack/react-query';
import { Toaster } from 'sonner';
import { ApiError, api } from './lib/api';
import { ThemeProvider, useTheme } from './components/theme';
import { Shell } from './components/layout';
import { Login } from './pages/login';
import { Overview } from './pages/overview';
import { HostsPage } from './pages/hosts';
import { HostDetail } from './pages/host';
import { ServicesPage } from './pages/services';
import { AppsPage } from './pages/apps';
import { MonitorsPage } from './pages/monitors';
import { IncidentsPage } from './pages/incidents';
import { AlertsPage } from './pages/alerts';
import { ActivityPage } from './pages/activity';
import { SettingsPage } from './pages/settings';
import '../css/app.css';

type Me = { user: { id: number; username: string } | null; setupRequired: boolean };

function Splash() {
    return (
        <div className="grid min-h-dvh place-items-center bg-background">
            <div className="flex items-center gap-2.5 text-[13px] text-muted-foreground">
                <span className="grid size-7 place-items-center rounded-lg border border-border bg-card">
                    <span className="size-2 rounded-sm bg-accent" />
                </span>
                Loading Fleet…
            </div>
        </div>
    );
}

function FleetApp() {
    const queryClient = useQueryClient();
    const { data, isLoading } = useQuery({
        queryKey: queryKeys.me,
        queryFn: () => api.get<Me>('/api/auth/me'),
        staleTime: 30000,
    });

    if (isLoading) return <Splash />;
    if (!data?.user) {
        return (
            <Login
                setupRequired={data?.setupRequired ?? false}
                onDone={() => {
                    void queryClient.invalidateQueries({ queryKey: queryKeys.me });
                }}
            />
        );
    }

    const logout = async () => {
        await api.post('/api/auth/logout');
        queryClient.clear();
    };

    return (
        <Shell user={data.user} onLogout={logout}>
            <Routes>
                <Route path="/" element={<Overview />} />
                <Route path="/hosts" element={<HostsPage />} />
                <Route path="/hosts/:id" element={<HostDetail />} />
                <Route path="/services" element={<ServicesPage />} />
                <Route path="/apps" element={<AppsPage />} />
                <Route path="/monitors" element={<MonitorsPage />} />
                <Route path="/incidents" element={<IncidentsPage />} />
                <Route path="/alerts" element={<AlertsPage />} />
                <Route path="/activity" element={<ActivityPage />} />
                <Route path="/settings" element={<SettingsPage />} />
                <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
        </Shell>
    );
}

const queryClient = new QueryClient({
    // An expired session surfaces as 401 on background queries: drop the
    // cached user data and reload into the login screen, once...
    queryCache: new QueryCache({
        onError: (error, query) => {
            if (error instanceof ApiError && error.status === 401 && query.queryKey[0] !== 'me') {
                queryClient.clear();
                window.location.assign('/');
            }
        },
    }),
    defaultOptions: {
        queries: {
            refetchOnWindowFocus: false,
            retry: 1,
            staleTime: 5000,
        },
    },
});

function ThemedToaster() {
    const { theme } = useTheme();
    return (
        <Toaster
            position="bottom-right"
            theme={theme}
            toastOptions={{
                style: {
                    background: 'var(--popover)',
                    border: '1px solid var(--border)',
                    color: 'var(--foreground)',
                    fontSize: '12.5px',
                    borderRadius: '10px',
                },
            }}
        />
    );
}

ReactDOM.createRoot(document.getElementById('root')!).render(
    <React.StrictMode>
        <ThemeProvider>
            <QueryClientProvider client={queryClient}>
                <BrowserRouter>
                    <FleetApp />
                </BrowserRouter>
                <ThemedToaster />
            </QueryClientProvider>
        </ThemeProvider>
    </React.StrictMode>,
);
