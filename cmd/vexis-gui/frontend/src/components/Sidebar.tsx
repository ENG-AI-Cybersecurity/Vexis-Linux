import { useDaemon } from '../hooks/useDaemon';

interface SidebarProps {
    onLabSelect: (labId: string | null) => void;
}

interface Lab {
    id: string;
    name: string;
    status: string;
}

export function Sidebar({ onLabSelect }: SidebarProps) {
    const { labs, loading } = useDaemon();

    return (
        <aside className="sidebar">
            <div className="sidebar-header">
                <h2>🧪 Labs</h2>
            </div>

            {loading && <div className="loading">Loading...</div>}

            <ul className="lab-list">
                {labs.map((lab: Lab) => (
                    <li
                        key={lab.id}
                        className={`lab-item ${lab.status}`}
                        onClick={() => onLabSelect(lab.id)}
                    >
                        <span className="lab-status">{lab.status === 'running' ? '🟢' : '⚫'}</span>
                        <span className="lab-name">{lab.name}</span>
                    </li>
                ))}
            </ul>

            <button className="new-lab-btn">+ New Lab</button>
        </aside>
    );
}
