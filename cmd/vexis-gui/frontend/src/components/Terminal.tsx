import React, { useRef, useEffect } from 'react';

interface TerminalProps {
    labId: string | null;
}

export function Terminal({ labId }: TerminalProps) {
    const terminalRef = useRef<HTMLDivElement>(null);
    const [input, setInput] = React.useState('');
    const [output, setOutput] = React.useState<string[]>([
        '$ VEXIS Terminal Ready',
        '$ Type commands to interact with your lab'
    ]);

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        if (!input.trim()) return;

        setOutput(prev => [...prev, `$ ${input}`, 'Command sent to lab...']);
        setInput('');
    };

    useEffect(() => {
        if (terminalRef.current) {
            terminalRef.current.scrollTop = terminalRef.current.scrollHeight;
        }
    }, [output]);

    return (
        <div className="terminal">
            <div className="terminal-header">
                <span>📟 Terminal</span>
                {labId && <span className="terminal-lab">Connected to: {labId}</span>}
            </div>
            <div className="terminal-output" ref={terminalRef}>
                {output.map((line, i) => (
                    <div key={i} className="terminal-line">{line}</div>
                ))}
            </div>
            <form className="terminal-input" onSubmit={handleSubmit}>
                <span className="prompt">$</span>
                <input
                    type="text"
                    value={input}
                    onChange={e => setInput(e.target.value)}
                    placeholder="Enter command..."
                    disabled={!labId}
                />
            </form>
        </div>
    );
}
