import { createContext, ReactNode, useCallback, useContext, useEffect, useRef, useState } from "react";
import { CheckCircle2, AlertTriangle, Info, X } from "lucide-react";

// In-app replacements for alert/confirm/prompt. Native dialogs are unreliable in the
// Wails webview (prompt() is a no-op on some platforms) and block the UI thread.

type ToastKind = "success" | "error" | "info";
interface Toast { id: number; kind: ToastKind; message: string }

interface DialogState {
    title: string;
    message?: string;
    confirmLabel: string;
    danger?: boolean;
    input?: { value: string; placeholder?: string };
    resolve: (value: string | boolean | null) => void;
}

interface FeedbackApi {
    toast: (message: string, kind?: ToastKind) => void;
    confirm: (title: string, opts?: { message?: string; confirmLabel?: string; danger?: boolean }) => Promise<boolean>;
    prompt: (title: string, opts?: { defaultValue?: string; placeholder?: string; confirmLabel?: string }) => Promise<string | null>;
}

const FeedbackContext = createContext<FeedbackApi | null>(null);

export function useFeedback(): FeedbackApi {
    const ctx = useContext(FeedbackContext);
    if (!ctx) throw new Error("useFeedback must be used inside <FeedbackProvider>");
    return ctx;
}

const ICONS = { success: CheckCircle2, error: AlertTriangle, info: Info };

export function FeedbackProvider({ children }: { children: ReactNode }) {
    const [toasts, setToasts] = useState<Toast[]>([]);
    const [dialog, setDialog] = useState<DialogState | null>(null);
    const nextId = useRef(1);

    const dismiss = useCallback((id: number) => setToasts(t => t.filter(x => x.id !== id)), []);

    const toast = useCallback((message: string, kind: ToastKind = "info") => {
        const id = nextId.current++;
        setToasts(t => [...t.slice(-3), { id, kind, message }]);
        setTimeout(() => dismiss(id), kind === "error" ? 6000 : 3500);
    }, [dismiss]);

    const confirm = useCallback<FeedbackApi["confirm"]>((title, opts = {}) =>
        new Promise(resolve => setDialog({
            title, message: opts.message, confirmLabel: opts.confirmLabel || "Confirm", danger: opts.danger,
            resolve: v => resolve(v === true),
        })), []);

    const prompt = useCallback<FeedbackApi["prompt"]>((title, opts = {}) =>
        new Promise(resolve => setDialog({
            title, confirmLabel: opts.confirmLabel || "OK",
            input: { value: opts.defaultValue || "", placeholder: opts.placeholder },
            resolve: v => resolve(typeof v === "string" ? v : null),
        })), []);

    const close = (value: string | boolean | null) => {
        dialog?.resolve(value);
        setDialog(null);
    };

    return (
        <FeedbackContext.Provider value={{ toast, confirm, prompt }}>
            {children}
            <div className="toast-stack" role="status" aria-live="polite">
                {toasts.map(t => {
                    const Icon = ICONS[t.kind];
                    return (
                        <div key={t.id} className={`toast ${t.kind}`}>
                            <Icon size={16} />
                            <span>{t.message}</span>
                            <button className="btn-icon sm" onClick={() => dismiss(t.id)} aria-label="Dismiss">
                                <X size={12} />
                            </button>
                        </div>
                    );
                })}
            </div>
            {dialog && <Dialog state={dialog} onClose={close} />}
        </FeedbackContext.Provider>
    );
}

function Dialog({ state, onClose }: { state: DialogState; onClose: (v: string | boolean | null) => void }) {
    const [value, setValue] = useState(state.input?.value ?? "");
    const inputRef = useRef<HTMLInputElement>(null);
    const okRef = useRef<HTMLButtonElement>(null);
    const cancel = () => onClose(state.input ? null : false);
    const submit = () => {
        if (state.input) {
            if (value.trim()) onClose(value.trim());
        } else {
            onClose(true);
        }
    };

    useEffect(() => {
        (state.input ? inputRef.current : okRef.current)?.focus();
        inputRef.current?.select();
        const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") cancel(); };
        window.addEventListener("keydown", onKey);
        return () => window.removeEventListener("keydown", onKey);
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    return (
        <div className="dialog-overlay" onMouseDown={e => { if (e.target === e.currentTarget) cancel(); }}>
            <form
                className="dialog"
                role="dialog"
                aria-modal="true"
                aria-labelledby="dialog-title"
                onSubmit={e => { e.preventDefault(); submit(); }}
            >
                <h3 id="dialog-title">{state.title}</h3>
                {state.message && <p>{state.message}</p>}
                {state.input && (
                    <input
                        ref={inputRef}
                        className="dialog-input"
                        value={value}
                        placeholder={state.input.placeholder}
                        onChange={e => setValue(e.target.value)}
                    />
                )}
                <div className="dialog-actions">
                    <button type="button" className="btn btn-secondary" onClick={cancel}>Cancel</button>
                    <button
                        ref={okRef}
                        type="submit"
                        className={`btn ${state.danger ? "btn-danger" : "btn-primary"}`}
                        disabled={!!state.input && !value.trim()}
                    >
                        {state.confirmLabel}
                    </button>
                </div>
            </form>
        </div>
    );
}
