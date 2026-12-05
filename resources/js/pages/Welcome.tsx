import { Form, usePage, usePoll } from '@inertiajs/react';
import type { ReactNode } from 'react';

import laravel from '../../images/laravel.svg';

interface Props {
    laravelVersion: string;
    visits: number;
    heartbeats: number;
    lastHeartbeatAt: string | null;
    jobsProcessed: number;
}

export default function Welcome({ laravelVersion, visits, heartbeats, lastHeartbeatAt, jobsProcessed }: Props) {
    const { toast } = usePage().flash;

    usePoll(5000, { only: ['visits', 'heartbeats', 'lastHeartbeatAt', 'jobsProcessed'] });

    return (
        <div className="flex min-h-screen flex-col items-center justify-center bg-zinc-50 px-6 py-16 text-zinc-700">
            <main className="flex w-full max-w-3xl flex-col gap-10">
                <header className="flex flex-col gap-4">
                    <img src={laravel} alt="Laravel" className="h-8 w-fit" />
                    <h1 className="font-serif text-5xl text-zinc-900">Laravel for Go, deployed with Ploi</h1>
                    <p className="max-w-2xl text-base leading-relaxed">
                        This demo is a single Go binary. Ploi builds it on the server, runs it behind nginx, and runs
                        its scheduler and queue worker. The numbers below are stored in SQLite.
                    </p>
                </header>

                {typeof toast === 'string' && (
                    <div role="status" className="rounded-lg bg-emerald-50 px-4 py-3 text-sm text-emerald-800">
                        {toast}
                    </div>
                )}

                <section className="grid gap-4 sm:grid-cols-3">
                    <Stat label="Visits" value={visits.toLocaleString()}>
                        Full page loads, counted by the web server.
                    </Stat>

                    <Stat label="Last scheduler heartbeat" value={lastHeartbeatAt ? timeAgo(lastHeartbeatAt) : 'Never'}>
                        {lastHeartbeatAt ? (
                            <>
                                {new Date(lastHeartbeatAt).toLocaleString()}, {heartbeats.toLocaleString()} in total.
                            </>
                        ) : (
                            <>
                                Enable the scheduler so <code>demo:heartbeat</code> runs every minute.
                            </>
                        )}
                    </Stat>

                    <Stat label="Jobs processed" value={jobsProcessed.toLocaleString()}>
                        <Form action="/demo-jobs" method="post" className="flex flex-col gap-2">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-fit rounded-md bg-[#F53003] px-3 py-1.5 text-sm font-medium text-white transition hover:bg-[#d42a02] disabled:opacity-50"
                                >
                                    Dispatch a job
                                </button>
                            )}
                        </Form>
                    </Stat>
                </section>
            </main>

            <footer className="mt-16 flex items-center gap-4 text-xs text-zinc-500">
                <span>Laravel for Go v{laravelVersion}</span>
                <a href="/up" className="underline decoration-zinc-400 underline-offset-4 hover:decoration-zinc-600">
                    Health check
                </a>
            </footer>
        </div>
    );
}

function Stat({ label, value, children }: { label: string; value: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-3 rounded-xl border border-zinc-200 bg-white p-5">
            <span className="text-xs font-medium tracking-wide text-zinc-500 uppercase">{label}</span>
            <span className="text-3xl font-semibold text-zinc-900">{value}</span>
            <div className="text-sm leading-relaxed text-zinc-500">{children}</div>
        </div>
    );
}

function timeAgo(timestamp: string): string {
    const seconds = Math.max(0, Math.round((Date.now() - new Date(timestamp).getTime()) / 1000));

    if (seconds < 60) {
        return `${seconds}s ago`;
    }

    if (seconds < 3600) {
        return `${Math.floor(seconds / 60)}m ago`;
    }

    return `${Math.floor(seconds / 3600)}h ago`;
}
