import { useMemo, useState } from "react";
import { ResponseData } from "../../types";
import { Copy, Check, WifiOff, WrapText } from "lucide-react";
import { CodeHighlighter } from "./CodeHighlighter";

interface ResponsePanelProps {
    response: ResponseData | null;
    loading: boolean;
}

const STATUS_TEXT: Record<number, string> = {
    100: "Continue", 101: "Switching Protocols",
    200: "OK", 201: "Created", 202: "Accepted", 204: "No Content", 206: "Partial Content",
    301: "Moved Permanently", 302: "Found", 304: "Not Modified", 307: "Temporary Redirect", 308: "Permanent Redirect",
    400: "Bad Request", 401: "Unauthorized", 403: "Forbidden", 404: "Not Found", 405: "Method Not Allowed",
    408: "Request Timeout", 409: "Conflict", 410: "Gone", 413: "Payload Too Large", 415: "Unsupported Media Type",
    422: "Unprocessable Entity", 429: "Too Many Requests",
    500: "Internal Server Error", 501: "Not Implemented", 502: "Bad Gateway", 503: "Service Unavailable", 504: "Gateway Timeout",
};

function formatBytes(n: number): string {
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    return `${(n / 1024 / 1024).toFixed(2)} MB`;
}

const formatTime = (ms: number) => (ms < 1000 ? `${ms} ms` : `${(ms / 1000).toFixed(2)} s`);

function statusKind(code: number) {
    if (code >= 200 && code < 300) return "success";
    if (code >= 300 && code < 400) return "neutral";
    return "error";
}

export function ResponsePanel({ response, loading }: ResponsePanelProps) {
    const [activeTab, setActiveTab] = useState<"body" | "headers">("body");
    const [copied, setCopied] = useState(false);
    const [wrap, setWrap] = useState(true);

    const view = useMemo(() => {
        if (!response) return null;
        const contentType = Object.entries(response.headers || {})
            .find(([k]) => k.toLowerCase() === "content-type")?.[1] || "";
        const trimmed = (response.body || "").trim();
        const looksJson = /^[[{]/.test(trimmed) && /[\]}]$/.test(trimmed);
        if (contentType.includes("json") || looksJson) {
            try {
                return { isJson: true, body: JSON.stringify(JSON.parse(response.body), null, 2) };
            } catch {
                // Declared JSON but not parseable: show as text.
            }
        }
        return { isJson: false, body: response.body || "" };
    }, [response]);

    const handleCopy = async () => {
        if (!view?.body) return;
        try {
            await navigator.clipboard.writeText(view.body);
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
        } catch (err) {
            console.error("Copy failed:", err);
        }
    };

    if (loading) {
        return (
            <div className="response-panel">
                <div className="loading-state">
                    <div className="spinner"></div>
                    <span>Sending request…</span>
                </div>
            </div>
        );
    }

    if (!response || !view) {
        return (
            <div className="response-panel">
                <div className="empty-response-state">
                    Enter a URL and press <strong>Send</strong> (Ctrl+Enter) to see the response here.
                </div>
            </div>
        );
    }

    if (response.statusCode === 0) {
        return (
            <div className="response-panel">
                <div className="response-header">
                    <div className="status-group">
                        <span className="status-badge error"><WifiOff size={12} /> No response</span>
                    </div>
                </div>
                <div className="response-error">{response.body || "The request failed before a response was received."}</div>
            </div>
        );
    }

    const headerEntries = Object.entries(response.headers || {}).sort(([a], [b]) => a.localeCompare(b));

    return (
        <div className="response-panel">
            <div className="response-header">
                <div className="status-group">
                    <span className={`status-badge ${statusKind(response.statusCode)}`}>
                        {response.statusCode} {STATUS_TEXT[response.statusCode] || ""}
                    </span>
                    <span className="meta-text" title="Time">{formatTime(response.timeMs)}</span>
                    <span className="meta-text" title="Body size">{formatBytes(response.size)}</span>
                </div>
            </div>

            <div className="tabs small" role="tablist">
                {(["body", "headers"] as const).map(t => (
                    <div
                        key={t}
                        role="tab"
                        tabIndex={0}
                        aria-selected={activeTab === t}
                        className={`tab ${activeTab === t ? "active" : ""}`}
                        onClick={() => setActiveTab(t)}
                        onKeyDown={e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); setActiveTab(t); } }}
                    >
                        {t === "body" ? "Body" : "Headers"}
                        {t === "headers" && <span className="count-badge">{headerEntries.length}</span>}
                    </div>
                ))}
            </div>

            <div className="response-content">
                {activeTab === "body" && (
                    <div className="response-body-container">
                        <div className="toolbar">
                            <div className="format-info">
                                <span className="badge">{view.isJson ? "JSON" : "Text"}</span>
                            </div>
                            <div className="toolbar-actions">
                                <button
                                    className={`btn-icon ${wrap ? "active" : ""}`}
                                    onClick={() => setWrap(w => !w)}
                                    title={wrap ? "Disable line wrap" : "Wrap long lines"}
                                    aria-pressed={wrap}
                                >
                                    <WrapText size={14} />
                                </button>
                                <button className="btn-icon" onClick={handleCopy} title="Copy body" aria-label="Copy body">
                                    {copied ? <Check size={14} color="var(--success)" /> : <Copy size={14} />}
                                </button>
                            </div>
                        </div>
                        <div className={`code-viewer ${wrap ? "wrap" : ""}`}>
                            {view.body ? (
                                <CodeHighlighter code={view.body} language={view.isJson ? "json" : "text"} />
                            ) : (
                                <div className="empty-response-state">Empty body</div>
                            )}
                        </div>
                    </div>
                )}

                {activeTab === "headers" && (
                    <div className="headers-list">
                        {headerEntries.map(([key, value]) => (
                            <div key={key} className="header-row">
                                <span className="header-key">{key}</span>
                                <span className="header-value">{value}</span>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}
