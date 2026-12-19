import { useState, useEffect, useCallback } from "react";
import { Sidebar, HistoryEntry } from "../Sidebar/Sidebar";
import { EndpointDef, RequestData, ResponseData, Collection, Environment, FormDataPart } from "../../types";
import { Archive } from "lucide-react";
import { RequestPanel } from "../Request/RequestPanel";
import { ResponsePanel } from "../Response/ResponsePanel";
import { GenerateCLIModal } from "../CLI/GenerateCLIModal";
import { EnvironmentSwitcher } from "../Environment/EnvironmentSwitcher";
import { useFeedback } from "../ui/Feedback";
import {
    ParseSpecDetails, ExecuteRequest, LoadCollection, SaveHistory, SaveCollection, DeleteCollection, Generate,
    SelectDirectory, LoadHistory, GetEnvironments, SaveEnvironment, DeleteEnvironment, DeleteHistoryItem, DeleteHistory,
    ImportCollections, SelectFile, ExportHistory, ExportCollection, SaveFileDialog
} from "../../../wailsjs/go/main/App"

const defaultEndpoint: EndpointDef = {
    method: "GET",
    path: "",
    summary: "",
    description: "",
    tags: [""],
};

const SIDEBAR_MIN = 220;
const SIDEBAR_MAX = 640;

const errorText = (err: unknown) => (err instanceof Error ? err.message : String(err));

/** Replace {{name}} with the environment's value; unknown names are left as-is. */
function substitute(text: string, vars: Record<string, string>): string {
    return text.replace(/\{\{\s*([^}]+?)\s*\}\}/g, (match, key) => (key in vars ? vars[key] : match));
}

function applyEnvironment(req: RequestData, env: Environment | null, specBaseUrl: string): RequestData {
    const vars: Record<string, string> = { ...(env?.variables || {}) };
    if (env?.base_url && !vars.baseUrl) vars.baseUrl = env.base_url;
    const out: RequestData = { ...req };

    const base = vars.baseUrl || specBaseUrl;
    if (base && !/^https?:\/\//i.test(out.url) && !out.url.startsWith("{{")) {
        out.url = base.replace(/\/$/, "") + (out.url.startsWith("/") ? out.url : "/" + out.url);
    }

    out.url = substitute(out.url, vars);
    out.body = substitute(out.body || "", vars);
    out.headers = Object.fromEntries(Object.entries(out.headers || {}).map(([k, v]) => [k, substitute(v, vars)]));
    if (out.formData) {
        out.formData = Object.fromEntries(
            Object.entries(out.formData).map(([k, p]): [string, FormDataPart] => [k, { ...p, value: substitute(p.value, vars) }])
        );
    }
    return out;
}

function parseHistory(rows: any[] | null): HistoryEntry[] {
    return (rows || []).map(item => {
        let request: RequestData | undefined;
        let statusCode = 0;
        try { request = JSON.parse(item.request || "{}"); } catch { /* corrupt row */ }
        try { statusCode = JSON.parse(item.response || "{}").statusCode || 0; } catch { /* corrupt row */ }
        const date = item.timestamp ? new Date(item.timestamp) : null;
        return {
            id: item.id,
            method: request?.method || "GET",
            url: request?.url || "",
            status: statusCode,
            time: date && !isNaN(date.getTime()) ? date.toLocaleString([], { dateStyle: "short", timeStyle: "short" }) : "",
            request,
        };
    });
}

export function MainLayout() {
    const { toast, confirm } = useFeedback();
    const [activeEndpoint, setActiveEndpoint] = useState<EndpointDef | null>(defaultEndpoint);
    const [response, setResponse] = useState<ResponseData | null>(null);
    const [loading, setLoading] = useState(false);
    const [endpoints, setEndpoints] = useState<EndpointDef[]>([]);
    const [baseUrl, setBaseUrl] = useState<string>("");
    const [history, setHistory] = useState<HistoryEntry[]>([]);
    const [collections, setCollections] = useState<Collection[]>([]);
    const [environments, setEnvironments] = useState<Environment[]>([]);
    const [activeEnv, setActiveEnv] = useState<Environment | null>(null);
    const [currentSpecPath, setCurrentSpecPath] = useState<string>("");
    const [specLoading, setSpecLoading] = useState(false);
    const [isGenerateModalOpen, setIsGenerateModalOpen] = useState(false);
    const [sidebarWidth, setSidebarWidth] = useState(300);
    const [isResizing, setIsResizing] = useState(false);

    const loadCollectionsFromDB = useCallback(async () => {
        try {
            setCollections((await LoadCollection()) || []);
        } catch (err) {
            toast(`Could not load collections: ${errorText(err)}`, "error");
        }
    }, [toast]);

    const loadEnvironmentsFromDB = useCallback(async () => {
        try {
            const data = ((await GetEnvironments()) as unknown as Environment[]) || [];
            setEnvironments(data);
            return data;
        } catch (err) {
            toast(`Could not load environments: ${errorText(err)}`, "error");
            return [];
        }
    }, [toast]);

    const loadHistoryFromDB = useCallback(async () => {
        try {
            setHistory(parseHistory(await LoadHistory()));
        } catch (err) {
            toast(`Could not load history: ${errorText(err)}`, "error");
        }
    }, [toast]);

    useEffect(() => {
        loadCollectionsFromDB();
        loadHistoryFromDB();
        loadEnvironmentsFromDB();
    }, [loadCollectionsFromDB, loadHistoryFromDB, loadEnvironmentsFromDB]);

    const handleSaveEnvironment = async (env: Environment): Promise<Environment> => {
        try {
            const saved = (await SaveEnvironment(env as any)) as unknown as Environment;
            await loadEnvironmentsFromDB();
            if (activeEnv?.name === saved.name) setActiveEnv(saved);
            toast(`Saved environment “${saved.name}”`, "success");
            return saved;
        } catch (err) {
            toast(`Could not save environment: ${errorText(err)}`, "error");
            throw err;
        }
    };

    const handleDeleteEnvironment = async (name: string) => {
        try {
            await DeleteEnvironment(name);
            await loadEnvironmentsFromDB();
            if (activeEnv?.name === name) setActiveEnv(null);
        } catch (err) {
            toast(`Could not delete environment: ${errorText(err)}`, "error");
        }
    };

    const handleSend = async (requestData: RequestData) => {
        setLoading(true);
        const req = applyEnvironment(requestData, activeEnv, baseUrl);
        const unresolved = req.url.match(/\{\{([^}]+)\}\}/);
        if (unresolved) {
            toast(`Variable {{${unresolved[1]}}} is not defined in ${activeEnv ? `“${activeEnv.name}”` : "any active environment"}`, "info");
        }
        try {
            const res = await ExecuteRequest(req as any);
            setResponse(res);
            try {
                await SaveHistory(req as any, res);
                await loadHistoryFromDB();
            } catch (err) {
                toast(`Request sent, but history was not saved: ${errorText(err)}`, "error");
            }
        } catch (err) {
            setResponse({ statusCode: 0, headers: {}, body: errorText(err), timeMs: 0, size: 0 });
        } finally {
            setLoading(false);
        }
    };

    const handleSave = async (requestData: RequestData, collectionName: string) => {
        try {
            const existing = collections.find(c => c.name === collectionName);
            const requests = [...(existing?.requests || []), requestData].map(r => ({
                ...r,
                body: typeof r.body === "string" ? r.body : "",
            }));
            await SaveCollection(collectionName, requests as any);
            await loadCollectionsFromDB();
            toast(`Saved to “${collectionName}”`, "success");
        } catch (err) {
            toast(`Could not save: ${errorText(err)}`, "error");
        }
    };

    const handleDeleteCollection = async (name: string) => {
        const ok = await confirm(`Delete collection “${name}”?`, {
            message: "All requests saved in it will be removed. This cannot be undone.",
            confirmLabel: "Delete",
            danger: true,
        });
        if (!ok) return;
        try {
            await DeleteCollection(name);
            await loadCollectionsFromDB();
        } catch (err) {
            toast(`Could not delete collection: ${errorText(err)}`, "error");
        }
    };

    const handleDeleteHistory = async (id: number) => {
        try {
            await DeleteHistoryItem(id);
            await loadHistoryFromDB();
        } catch (err) {
            toast(`Could not delete history item: ${errorText(err)}`, "error");
        }
    };

    const handleDeleteAllHistory = async () => {
        const ok = await confirm("Clear all history?", {
            message: "Every recorded request and response will be removed. This cannot be undone.",
            confirmLabel: "Clear history",
            danger: true,
        });
        if (!ok) return;
        try {
            await DeleteHistory();
            await loadHistoryFromDB();
        } catch (err) {
            toast(`Could not clear history: ${errorText(err)}`, "error");
        }
    };

    const loadSpec = async (path: string) => {
        const trimmed = path.trim();
        if (!trimmed) return;
        setSpecLoading(true);
        try {
            const data: any = await ParseSpecDetails(trimmed);
            setEndpoints(data.endpoints || []);
            setBaseUrl(data.baseUrl || "");
            setCurrentSpecPath(trimmed);
            toast(`Loaded ${data.endpoints?.length ?? 0} endpoints`, "success");
        } catch (err) {
            toast(`Could not load spec: ${errorText(err)}`, "error");
        } finally {
            setSpecLoading(false);
        }
    };

    const handleGenerateCLI = async (moduleName: string, outputDir: string) => {
        return Generate(currentSpecPath, outputDir, moduleName);
    };

    useEffect(() => {
        if (!isResizing) return;
        const onMove = (e: MouseEvent) => setSidebarWidth(Math.min(SIDEBAR_MAX, Math.max(SIDEBAR_MIN, e.clientX)));
        const onUp = () => setIsResizing(false);
        document.addEventListener("mousemove", onMove);
        document.addEventListener("mouseup", onUp);
        return () => {
            document.removeEventListener("mousemove", onMove);
            document.removeEventListener("mouseup", onUp);
        };
    }, [isResizing]);

    const handleImportCollection = async () => {
        try {
            const path = await SelectFile();
            if (!path) return;
            await ImportCollections(path);
            await loadCollectionsFromDB();
            toast("Collection imported", "success");
        } catch (err) {
            toast(`Import failed: ${errorText(err)}`, "error");
        }
    };

    const handleExportHistory = async () => {
        try {
            const path = await SaveFileDialog("Export History", "history.json", [{ DisplayName: "JSON Files", Pattern: "*.json" }]);
            if (!path) return;
            await ExportHistory(path);
            toast("History exported", "success");
        } catch (err) {
            toast(`Export failed: ${errorText(err)}`, "error");
        }
    };

    const handleExportCollection = async (name: string) => {
        try {
            const path = await SaveFileDialog(`Export Collection: ${name}`, `${name}.json`, [{ DisplayName: "JSON Files", Pattern: "*.json" }]);
            if (!path) return;
            await ExportCollection(name, path);
            toast(`Exported “${name}”`, "success");
        } catch (err) {
            toast(`Export failed: ${errorText(err)}`, "error");
        }
    };

    const selectEndpoint = (ep: EndpointDef) => {
        setActiveEndpoint(ep);
        setResponse(null);
    };

    const title = activeEndpoint?.summary || (activeEndpoint?.path ? activeEndpoint.path : "New request");

    return (
        <div className={`main-layout ${isResizing ? "resizing" : ""}`}>
            <Sidebar
                endpoints={endpoints}
                onSelect={selectEndpoint}
                activeEndpoint={activeEndpoint}
                onLoadSpec={loadSpec}
                specLoading={specLoading}
                onNewRequest={() => selectEndpoint({ ...defaultEndpoint })}
                onDeleteCollection={handleDeleteCollection}
                onImportCollection={handleImportCollection}
                onExportCollection={handleExportCollection}
                onExportHistory={handleExportHistory}
                onDeleteHistory={handleDeleteHistory}
                onDeleteAllHistory={handleDeleteAllHistory}
                width={sidebarWidth}
                historyItems={history}
                collections={collections}
            />
            <div
                className={`resize-handle ${isResizing ? "active" : ""}`}
                role="separator"
                aria-orientation="vertical"
                aria-label="Resize sidebar"
                aria-valuenow={sidebarWidth}
                aria-valuemin={SIDEBAR_MIN}
                aria-valuemax={SIDEBAR_MAX}
                tabIndex={0}
                onMouseDown={e => { e.preventDefault(); setIsResizing(true); }}
                onDoubleClick={() => setSidebarWidth(300)}
                onKeyDown={e => {
                    if (e.key === "ArrowLeft") setSidebarWidth(w => Math.max(SIDEBAR_MIN, w - 20));
                    if (e.key === "ArrowRight") setSidebarWidth(w => Math.min(SIDEBAR_MAX, w + 20));
                }}
            />
            <div className="content-area">
                {activeEndpoint ? (
                    <div className="workspace">
                        <div className="workspace-header">
                            <h2 title={title}>{title}</h2>
                            <EnvironmentSwitcher
                                environments={environments}
                                activeEnv={activeEnv}
                                onSelect={setActiveEnv}
                                onSave={handleSaveEnvironment}
                                onDelete={handleDeleteEnvironment}
                            />
                        </div>
                        {activeEndpoint.description && <p className="endpoint-description">{activeEndpoint.description}</p>}

                        <RequestPanel
                            endpoint={activeEndpoint}
                            loading={loading}
                            onSend={handleSend}
                            onSave={handleSave}
                            onShowGenerateModal={() => setIsGenerateModalOpen(true)}
                        />
                        <ResponsePanel response={response} loading={loading} />
                    </div>
                ) : (
                    <div className="empty-state">
                        <Archive size={48} />
                        <h3>Select an endpoint to start</h3>
                    </div>
                )}
            </div>

            <GenerateCLIModal
                isOpen={isGenerateModalOpen}
                onClose={() => setIsGenerateModalOpen(false)}
                onGenerate={handleGenerateCLI}
                onSelectDir={SelectDirectory}
                specPath={currentSpecPath}
            />
        </div>
    );
}
