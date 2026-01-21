import { useState, useEffect } from 'react';

declare global {
    interface Window {
        go?: {
            main?: {
                App?: {
                    ListLabs: () => Promise<any[]>;
                    StartLab: (id: string) => Promise<void>;
                    StopLab: (id: string) => Promise<void>;
                };
            };
        };
    }
}

interface Lab {
    id: string;
    name: string;
    status: string;
}

export function useDaemon() {
    const [labs, setLabs] = useState<Lab[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const fetchLabs = async () => {
            try {
                if (window.go?.main?.App) {
                    const data = await window.go.main.App.ListLabs();
                    setLabs(data || []);
                } else {
                    // Mock data for development
                    setLabs([
                        { id: 'kali-1', name: 'Kali Linux', status: 'stopped' },
                        { id: 'ubuntu-1', name: 'Ubuntu', status: 'running' },
                    ]);
                }
            } catch (err) {
                setError(String(err));
            } finally {
                setLoading(false);
            }
        };

        fetchLabs();
        const interval = setInterval(fetchLabs, 5000);
        return () => clearInterval(interval);
    }, []);

    const startLab = async (id: string) => {
        if (window.go?.main?.App) {
            await window.go.main.App.StartLab(id);
        }
    };

    const stopLab = async (id: string) => {
        if (window.go?.main?.App) {
            await window.go.main.App.StopLab(id);
        }
    };

    return { labs, loading, error, startLab, stopLab };
}
