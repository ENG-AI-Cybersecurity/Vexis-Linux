import React from 'react';
import { Sidebar } from './components/Sidebar';
import { LabView } from './components/LabView';
import { Terminal } from './components/Terminal';
import { StatusBar } from './components/StatusBar';

function App() {
    const [selectedLab, setSelectedLab] = React.useState<string | null>(null);

    return (
        <div className="app">
            <Sidebar onLabSelect={setSelectedLab} />
            <main className="main-content">
                <LabView labId={selectedLab} />
                <Terminal labId={selectedLab} />
            </main>
            <StatusBar />
        </div>
    );
}

export default App;
