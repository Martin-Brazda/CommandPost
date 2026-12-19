import { useState, useEffect, useRef } from "react";
import { EndpointDef, RequestData, KeyValueItem, AuthConfig, FormDataPart } from "../../types";
import { Send, Save } from "lucide-react";
import { KeyValueEditor, newRow } from "./KeyValueEditor";
import { AuthPanel } from "./AuthPanel";
import { CLIPreview } from "../CLI/CLIPreview";
import { useFeedback } from "../ui/Feedback";

interface RequestPanelProps {
    endpoint: EndpointDef;
    loading?: boolean;
    onSend: (data: RequestData) => void;
    onSave?: (data: RequestData, collectionName: string) => void;
    onShowGenerateModal?: () => void;
}

type BodyType = "raw" | "form-data" | "x-www-form-urlencoded";

const METHODS = ["GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"];
const REQUEST_TIMEOUT_MS = 30000;
const URLENCODED = "application/x-www-form-urlencoded";

// encodeURIComponent, but keep {{env}} placeholders readable and substitutable.
const encodeKeepVars = (s: string) =>
    encodeURIComponent(s).replace(/%7B%7B/g, "{{").replace(/%7D%7D/g, "}}");

const safeDecode = (s: string) => {
    try { return decodeURIComponent(s.replace(/\+/g, " ")); } catch { return s; }
};

function parsePairs(query: string): KeyValueItem[] {
    const rows = query
        .split("&")
        .filter(Boolean)
        .map(part => {
            const eq = part.indexOf("=");
            const key = eq === -1 ? part : part.slice(0, eq);
            const value = eq === -1 ? "" : part.slice(eq + 1);
            return { ...newRow(), key: safeDecode(key), value: safeDecode(value) };
        });
    return [...rows, newRow()];
}

const queryOf = (url: string) => {
    const i = url.indexOf("?");
    return i === -1 ? "" : url.slice(i + 1);
};

function withQuery(url: string, params: KeyValueItem[]): string {
    const base = url.split("?")[0];
    const parts = params.filter(p => p.enabled && p.key).map(p => `${encodeKeepVars(p.key)}=${encodeKeepVars(p.value)}`);
    return parts.length ? `${base}?${parts.join("&")}` : base;
}

function defaultHeaders(): KeyValueItem[] {
    return [{ ...newRow(), key: "Content-Type", value: "application/json" }, newRow()];
}

function headersFrom(record: Record<string, string>): KeyValueItem[] {
    return [...Object.entries(record).map(([key, value]) => ({ ...newRow(), key, value })), newRow()];
}

export function RequestPanel({ endpoint, loading, onSend, onSave, onShowGenerateModal }: RequestPanelProps) {
    const { prompt } = useFeedback();
    const [url, setUrl] = useState(endpoint.path);
    const [method, setMethod] = useState(endpoint.method);
    const [activeTab, setActiveTab] = useState("params");
    const [body, setBody] = useState("{}");
    const [bodyType, setBodyType] = useState<BodyType>("raw");
    const [formDataItems, setFormDataItems] = useState<KeyValueItem[]>([newRow()]);
    const [urlEncodedItems, setUrlEncodedItems] = useState<KeyValueItem[]>([newRow()]);
    const [params, setParams] = useState<KeyValueItem[]>([newRow()]);
    const [headers, setHeaders] = useState<KeyValueItem[]>(defaultHeaders);
    const [auth, setAuth] = useState<AuthConfig>({ type: "none" });
    const urlInputRef = useRef<HTMLInputElement>(null);

    // Load the selected endpoint, or restore a saved/history request in full.
    useEffect(() => {
        const saved = endpoint.request;
        const path = saved?.url ?? endpoint.path;
        setUrl(path);
        setMethod((saved?.method || endpoint.method || "GET").toUpperCase());
        setParams(parsePairs(queryOf(path)));
        setAuth({ type: "none" });
        setFormDataItems([newRow()]);
        setUrlEncodedItems([newRow()]);

        if (!saved) {
            setHeaders(defaultHeaders());
            setBody("{}");
            setBodyType("raw");
            return;
        }

        const savedHeaders = { ...(saved.headers || {}) };
        const contentType = Object.entries(savedHeaders).find(([k]) => k.toLowerCase() === "content-type")?.[1] || "";
        const formEntries = Object.entries(saved.formData || {});

        if (formEntries.length) {
            setBodyType("form-data");
            setFormDataItems([
                ...formEntries.map(([key, part]) => ({ ...newRow(), key, value: part.value, isFile: part.isFile })),
                newRow(),
            ]);
            setBody("{}");
        } else if (contentType.includes(URLENCODED)) {
            setBodyType("x-www-form-urlencoded");
            setUrlEncodedItems(parsePairs(saved.body || ""));
            setBody("{}");
        } else {
            setBodyType("raw");
            setBody(saved.body || "");
        }
        setHeaders(headersFrom(savedHeaders));
    }, [endpoint]);

    const handleUrlChange = (value: string) => {
        setUrl(value);
        setParams(parsePairs(queryOf(value)));
    };

    const handleParamsChange = (items: KeyValueItem[]) => {
        setParams(items);
        setUrl(current => withQuery(current, items));
    };

    const buildRequestData = (): RequestData => {
        const headerRecord: Record<string, string> = {};
        headers.forEach(h => {
            if (h.enabled && h.key) headerRecord[h.key] = h.value;
        });
        const setContentType = (value: string) => {
            for (const k of Object.keys(headerRecord)) {
                if (k.toLowerCase() === "content-type") delete headerRecord[k];
            }
            headerRecord["Content-Type"] = value;
        };

        let finalUrl = url;
        if (auth.type === "bearer" && auth.bearerToken) {
            headerRecord["Authorization"] = `Bearer ${auth.bearerToken}`;
        } else if (auth.type === "basic" && auth.basicUsername) {
            headerRecord["Authorization"] = `Basic ${btoa(`${auth.basicUsername}:${auth.basicPassword || ""}`)}`;
        } else if (auth.type === "api_key" && auth.apiKey && auth.apiKeyKey) {
            if (auth.apiKeyIn === "query") {
                const connector = finalUrl.includes("?") ? "&" : "?";
                finalUrl += `${connector}${encodeURIComponent(auth.apiKeyKey)}=${encodeURIComponent(auth.apiKey)}`;
            } else {
                headerRecord[auth.apiKeyKey] = auth.apiKey;
            }
        } else if (auth.type === "oauth" && auth.oauthToken) {
            headerRecord["Authorization"] = `Bearer ${auth.oauthToken}`;
        } else if (auth.type === "oauth2" && auth.oauth2Config?.accessToken) {
            headerRecord["Authorization"] = `${auth.oauth2Config.headerPrefix || "Bearer"} ${auth.oauth2Config.accessToken}`;
        }

        const base = { method, url: finalUrl, headers: headerRecord, timeout: REQUEST_TIMEOUT_MS };

        if (bodyType === "form-data") {
            const formData: Record<string, FormDataPart> = {};
            formDataItems.forEach(f => {
                if (f.enabled && f.key) formData[f.key] = { value: f.value, isFile: !!f.isFile };
            });
            // The backend sets the real multipart Content-Type with its boundary.
            setContentType("multipart/form-data");
            return { ...base, body: "", formData };
        }
        if (bodyType === "x-www-form-urlencoded") {
            const encoded = urlEncodedItems
                .filter(f => f.enabled && f.key)
                .map(f => `${encodeKeepVars(f.key)}=${encodeKeepVars(f.value)}`)
                .join("&");
            setContentType(URLENCODED);
            return { ...base, body: encoded, formData: {} };
        }
        return { ...base, body, formData: {} };
    };

    const handleSend = () => {
        if (loading || !url.trim()) return;
        onSend(buildRequestData());
    };

    const handleSave = async () => {
        if (!onSave) return;
        const collectionName = await prompt("Save request to collection", {
            defaultValue: endpoint.tags?.[0] && endpoint.tags[0] !== "History" ? endpoint.tags[0] : "My Requests",
            placeholder: "Collection name",
            confirmLabel: "Save",
        });
        if (collectionName) onSave(buildRequestData(), collectionName);
    };

    // Ctrl/Cmd+Enter sends from anywhere in the panel.
    const onKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === "Enter" && (e.ctrlKey || e.metaKey)) {
            e.preventDefault();
            handleSend();
        }
    };

    const tabs: { id: string; label: string; count?: number }[] = [
        { id: "params", label: "Params", count: params.filter(p => p.enabled && p.key).length },
        { id: "auth", label: "Authorization" },
        { id: "headers", label: "Headers", count: headers.filter(h => h.enabled && h.key).length },
        { id: "body", label: "Body" },
    ];

    return (
        <div className="request-panel" onKeyDown={onKeyDown}>
            <form className="request-bar" onSubmit={e => { e.preventDefault(); handleSend(); }}>
                <select
                    className={`method-select ${method.toLowerCase()}`}
                    value={method}
                    aria-label="HTTP method"
                    onChange={e => setMethod(e.target.value)}
                >
                    {(METHODS.includes(method) ? METHODS : [method, ...METHODS]).map(m => (
                        <option key={m} value={m}>{m}</option>
                    ))}
                </select>
                <input
                    ref={urlInputRef}
                    className="url-input"
                    value={url}
                    aria-label="Request URL"
                    onChange={e => handleUrlChange(e.target.value)}
                    placeholder="Enter URL or path, e.g. https://api.example.com/users"
                    spellCheck={false}
                />
                <button
                    type="submit"
                    className={`btn btn-primary ${loading ? "sending" : ""}`}
                    disabled={loading || !url.trim()}
                    title="Send (Ctrl+Enter)"
                >
                    <Send size={16} /> {loading ? "Sending…" : "Send"}
                </button>
                {onSave && (
                    <button type="button" className="btn btn-secondary icon-only" onClick={handleSave} title="Save to collection" aria-label="Save to collection">
                        <Save size={16} />
                    </button>
                )}
            </form>

            <div className="tabs" role="tablist">
                {tabs.map(t => (
                    <div
                        key={t.id}
                        role="tab"
                        tabIndex={0}
                        aria-selected={activeTab === t.id}
                        className={`tab ${activeTab === t.id ? "active" : ""}`}
                        onClick={() => setActiveTab(t.id)}
                        onKeyDown={e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); setActiveTab(t.id); } }}
                    >
                        {t.label}
                        {!!t.count && <span className="count-badge">{t.count}</span>}
                        {t.id === "auth" && auth.type !== "none" && <span className="count-badge">on</span>}
                    </div>
                ))}
            </div>

            <div className="tab-content">
                {activeTab === "params" && (
                    <KeyValueEditor items={params} onChange={handleParamsChange} title="Query Params" />
                )}

                {activeTab === "auth" && <AuthPanel auth={auth} onChange={setAuth} />}

                {activeTab === "headers" && (
                    <KeyValueEditor items={headers} onChange={setHeaders} title="Request Headers" />
                )}

                {activeTab === "body" && (
                    <div className="body-editor">
                        <div className="radio-group" role="radiogroup" aria-label="Body type">
                            {(["raw", "form-data", "x-www-form-urlencoded"] as BodyType[]).map(t => (
                                <label key={t}>
                                    <input
                                        type="radio"
                                        name="bodyType"
                                        value={t}
                                        checked={bodyType === t}
                                        onChange={() => setBodyType(t)}
                                    /> {t}
                                </label>
                            ))}
                        </div>
                        {(method === "GET" || method === "HEAD") && (
                            <p className="help-text">{method} requests are sent without a body.</p>
                        )}
                        <div className="editor-container">
                            {bodyType === "raw" ? (
                                <textarea
                                    className="code-editor"
                                    value={body}
                                    aria-label="Raw request body"
                                    spellCheck={false}
                                    onChange={e => setBody(e.target.value)}
                                />
                            ) : bodyType === "form-data" ? (
                                <KeyValueEditor items={formDataItems} onChange={setFormDataItems} title="Form Data" allowFileUpload />
                            ) : (
                                <KeyValueEditor items={urlEncodedItems} onChange={setUrlEncodedItems} title="x-www-form-urlencoded" />
                            )}
                        </div>
                    </div>
                )}
            </div>

            <div className="cli-section">
                <CLIPreview
                    method={method}
                    url={url}
                    path={endpoint.path}
                    headers={headers}
                    params={params}
                    auth={auth}
                    body={body}
                    onShowGenerateModal={onShowGenerateModal}
                />
            </div>
        </div>
    );
}
