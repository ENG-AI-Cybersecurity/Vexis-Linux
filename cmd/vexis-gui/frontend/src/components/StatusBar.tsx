export function StatusBar() {
    return (
        <footer className="status-bar">
            <div className="status-left">
                <span className="status-item">🟢 Daemon: Connected</span>
                <span className="status-item">📦 Packs: 0</span>
            </div>
            <div className="status-right">
                <span className="status-item">VEXIS v0.1.0</span>
            </div>
        </footer>
    );
}
