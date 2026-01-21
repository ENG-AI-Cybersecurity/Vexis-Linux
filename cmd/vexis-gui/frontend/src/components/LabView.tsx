interface LabViewProps {
    labId: string | null;
}

export function LabView({ labId }: LabViewProps) {
    if (!labId) {
        return (
            <div className="lab-view empty">
                <h1>🚀 VEXIS</h1>
                <p>Select a lab from the sidebar to begin</p>
            </div>
        );
    }

    return (
        <div className="lab-view">
            <div className="lab-header">
                <h2>Lab: {labId}</h2>
                <div className="lab-controls">
                    <button className="start-btn">▶ Start</button>
                    <button className="stop-btn">⏹ Stop</button>
                    <button className="restart-btn">🔄 Restart</button>
                </div>
            </div>
            <div className="lab-content">
                {/* Lab streaming content goes here */}
            </div>
        </div>
    );
}
