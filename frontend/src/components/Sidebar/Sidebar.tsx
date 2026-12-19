import { EndpointDef, Collection, RequestData } from "../../types";
import { Folder, ChevronRight, ChevronDown, History, Trash2, Database, Globe, FileUp, Download, Plus, Loader2, Search, X } from "lucide-react";
import { useState, KeyboardEvent } from "react";

export interface HistoryEntry {
    id: number;
    method: string;
    url: string;
    status: number;
    time: string;
    request?: RequestData;
}

/** Makes a div behave like a button for keyboard users. */
const pressable = (action: () => void) => ({
    role: "button",
    tabIndex: 0,
    onClick: action,
    onKeyDown: (e: KeyboardEvent) => {
        if (e.target !== e.currentTarget) return;
        if (e.key === "Enter" || e.key === " ") {
            e.preventDefault();
            action();
        }
    },
});

const statusClass = (status: number) => (status === 0 ? "neutral" : status < 400 ? "success" : "error");

interface SidebarProps {
    endpoints: EndpointDef[];
    collections?: Collection[];
    historyItems?: HistoryEntry[];
    onSelect: (endpoint: EndpointDef) => void;
    activeEndpoint: EndpointDef | null;
    onLoadSpec: (path: string) => void;
    specLoading?: boolean;
    onNewRequest?: () => void;
    onDeleteCollection?: (name: string) => void;
    onImportCollection?: () => void;
    onExportCollection?: (name: string) => void;
    onExportHistory?: () => void;
    onDeleteHistory?: (id: number) => void;
    onDeleteAllHistory?: () => void;
    width?: number;
}

export function Sidebar({
    endpoints = [],
    onSelect,
    activeEndpoint,
    onLoadSpec,
    specLoading,
    onNewRequest,
    onDeleteCollection,
    onImportCollection,
    onExportCollection,
    onExportHistory,
    onDeleteHistory,
    onDeleteAllHistory,
    width,
    collections = [],
    historyItems = []
}: SidebarProps) {
    const [activeTab, setActiveTab] = useState<'collections' | 'history'>('collections');
    const [expandedTags, setExpandedTags] = useState<Record<string, boolean>>({});
    const [searchTerm, setSearchTerm] = useState("");
    const [specPath, setSpecPath] = useState("");
    const term = searchTerm.trim().toLowerCase();

    const toggleTag = (tag: string, prefix: 'col_' | 'tag_') => {
        const key = prefix + tag;
        setExpandedTags(prev => ({ ...prev, [key]: !prev[key] }));
    };

    const filteredEndpoints = endpoints.filter(ep =>
        ep.path?.toLowerCase().includes(term) ||
        ep.summary?.toLowerCase().includes(term) ||
        ep.method?.toLowerCase() === term
    );
    // While searching, show every match instead of making the user open each group.
    const isOpen = (key: string) => !!term || !!expandedTags[key];

    const grouped = filteredEndpoints.reduce((acc, ep) => {
        const tag = ep.tags?.[0] || "Default";
        if (!acc[tag]) acc[tag] = [];
        acc[tag].push(ep);
        return acc;
    }, {} as Record<string, EndpointDef[]>);

    const filteredCollections = collections.map(col => ({
        ...col,
        requests: col.name?.toLowerCase().includes(term)
            ? col.requests
            : col.requests.filter(req => req.url?.toLowerCase().includes(term))
    })).filter(col => !term || col.requests.length > 0);

    const filteredHistory = historyItems.filter(h =>
        !term || h.url.toLowerCase().includes(term) || h.method.toLowerCase() === term || String(h.status) === term
    );

    return (
        <div className="sidebar" style={{ width: width ? `${width}px` : undefined }}>
            <div className="sidebar-search-area">
                <form
                    className="spec-form"
                    onSubmit={e => { e.preventDefault(); onLoadSpec(specPath); }}
                >
                    <input
                        type="text"
                        className="sidebar-input"
                        placeholder="OpenAPI spec path or URL"
                        aria-label="OpenAPI spec path or URL"
                        value={specPath}
                        onChange={e => setSpecPath(e.target.value)}
                        spellCheck={false}
                    />
                    <button type="submit" className="btn btn-secondary sm" disabled={specLoading || !specPath.trim()}>
                        {specLoading ? <Loader2 size={14} className="spin" /> : "Load"}
                    </button>
                </form>
                <div className="search-input-wrapper">
                    <Search size={13} className="search-icon" />
                    <input
                        type="text"
                        className="sidebar-input with-icon"
                        placeholder={activeTab === 'history' ? "Filter history…" : "Filter endpoints and collections…"}
                        aria-label="Filter"
                        value={searchTerm}
                        onChange={(e) => setSearchTerm(e.target.value)}
                        onKeyDown={e => { if (e.key === "Escape") setSearchTerm(""); }}
                    />
                    {searchTerm && (
                        <button
                            type="button"
                            className="search-clear-btn"
                            aria-label="Clear filter"
                            onClick={() => setSearchTerm("")}
                        ><X size={12} /></button>
                    )}
                </div>
                {onNewRequest && (
                    <button type="button" className="btn btn-primary sm new-request-btn" onClick={onNewRequest}>
                        <Plus size={14} /> New request
                    </button>
                )}
            </div>
            <div className="sidebar-tabs">
                <div
                    className={`sidebar-tab ${activeTab === 'collections' ? 'active' : ''}`}
                    {...pressable(() => setActiveTab('collections'))}
                >
                    <Folder size={16} /> Collections
                </div>
                <div
                    className={`sidebar-tab ${activeTab === 'history' ? 'active' : ''}`}
                    {...pressable(() => setActiveTab('history'))}
                >
                    <History size={16} /> History
                    {historyItems.length > 0 && <span className="count-badge">{historyItems.length}</span>}
                </div>
            </div>

            <div className="sidebar-content">
                {activeTab === 'collections' ? (
                    <>
                        {Object.keys(grouped).length === 0 && filteredCollections.length === 0 && (
                            <div className="empty-sidebar">
                                {term ? (
                                    <span>Nothing matches “{searchTerm}”</span>
                                ) : (
                                    <>
                                        <span>No endpoints or collections yet</span>
                                        <span className="empty-hint">Load an OpenAPI spec above, or import a Postman collection.</span>
                                        {onImportCollection && (
                                            <button className="btn-text sm" onClick={onImportCollection}>
                                                <FileUp size={12} /> Import collection
                                            </button>
                                        )}
                                    </>
                                )}
                            </div>
                        )}

                        {filteredCollections.length > 0 && (
                            <div className="sidebar-section">
                                <div className="sidebar-section-header">
                                    <div className="section-title">
                                        <Database size={14} />
                                        <span>Saved Collections</span>
                                    </div>
                                    {onImportCollection && (
                                        <button
                                            className="btn-icon sm"
                                            onClick={(e) => {
                                                e.stopPropagation();
                                                onImportCollection();
                                            }}
                                            title="Import Postman Collection"
                                        >
                                            <FileUp size={14} />
                                        </button>
                                    )}
                                </div>
                                {filteredCollections.map(col => (
                                    <div key={col.name} className="collection-card">
                                        <div className="collection-header" aria-expanded={isOpen(`col_${col.name}`)} {...pressable(() => toggleTag(col.name, 'col_'))}>
                                            <div className="collection-info">
                                                {isOpen(`col_${col.name}`) ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                                                <span>{col.name}</span>
                                            </div>
                                            <div className="collection-actions">
                                                <span className="count-badge">{col.requests.length}</span>
                                                {onExportCollection && (
                                                    <button
                                                        className="btn-icon sm"
                                                        onClick={(e) => {
                                                            e.stopPropagation();
                                                            onExportCollection(col.name);
                                                        }}
                                                        title="Export Collection"
                                                    >
                                                        <Download size={12} />
                                                    </button>
                                                )}
                                                {onDeleteCollection && (
                                                    <button
                                                        className="btn-icon danger sm"
                                                        onClick={(e) => {
                                                            e.stopPropagation();
                                                            if (onDeleteCollection) {
                                                                onDeleteCollection(col.name);
                                                            }
                                                        }}
                                                        title="Delete Collection"
                                                    >
                                                        <Trash2 size={12} />
                                                    </button>
                                                )}
                                            </div>
                                        </div>
                                        {isOpen(`col_${col.name}`) && (
                                            <div className="collection-requests">
                                                {col.requests.map((req, i) => (
                                                    <div
                                                        key={i}
                                                        className={`collection-item ${activeEndpoint?.request === req ? 'active' : ''}`}
                                                        title={req.url}
                                                        {...pressable(() => onSelect({
                                                            method: req.method,
                                                            path: req.url,
                                                            summary: `${col.name} › ${req.method} ${req.url.replace(/^https?:\/\/[^/]+/, '') || req.url}`,
                                                            description: '',
                                                            tags: [col.name],
                                                            request: req,
                                                        }))}
                                                    >
                                                        <span className={`method-badge ${req.method?.toLowerCase() || 'get'}`}>{req.method || 'GET'}</span>
                                                        <span className="req-url">{req.url}</span>
                                                    </div>
                                                ))}
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}

                        {/* Render Spec Collections Section */}
                        {Object.keys(grouped).length > 0 && (
                            <div className="sidebar-section">
                                <div className="sidebar-section-header">
                                    <div className="section-title">
                                        <Globe size={14} />
                                        <span>API Endpoints</span>
                                    </div>
                                </div>
                                {Object.entries(grouped).map(([tag, eps]) => (
                                    <div key={tag} className="tag-group">
                                        <div
                                            className="tag-header"
                                            aria-expanded={isOpen(`tag_${tag}`)}
                                            {...pressable(() => toggleTag(tag, 'tag_'))}
                                        >
                                            {isOpen(`tag_${tag}`) ? <ChevronDown size={14} /> : <ChevronRight size={14} />}
                                            <Folder size={14} className="icon" />
                                            <span>{tag}</span>
                                            <span className="count-badge">{eps.length}</span>
                                        </div>
                                        {isOpen(`tag_${tag}`) && (
                                            <div className="tag-items">
                                                {eps.map((ep) => (
                                                    <div
                                                        key={ep.method + ep.path}
                                                        className={`sidebar-item ${activeEndpoint === ep ? 'active' : ''}`}
                                                        title={`${ep.method} ${ep.path}`}
                                                        {...pressable(() => onSelect(ep))}
                                                    >
                                                        <span className={`method-badge ${ep.method?.toLowerCase() || 'get'}`}>{ep.method || 'GET'}</span>
                                                        <span className={`summary ${!ep.summary ? 'path-fallback' : ''}`}>
                                                            {ep.summary || ep.path}
                                                        </span>
                                                    </div>
                                                ))}
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </>
                ) : (
                    <div className="history-list">
                        <div className="history-header-actions">
                            <div className="history-info">
                                <span className="history-count">
                                    {term ? `${filteredHistory.length} of ${historyItems.length}` : historyItems.length} {historyItems.length === 1 ? 'request' : 'requests'}
                                </span>
                                {onExportHistory && historyItems.length > 0 && (
                                    <button
                                        className="btn-icon sm"
                                        onClick={onExportHistory}
                                        title="Export History"
                                    >
                                        <Download size={14} />
                                    </button>
                                )}
                            </div>
                            {historyItems.length > 0 && onDeleteAllHistory && (
                                <button
                                    className="btn-text danger sm"
                                    onClick={onDeleteAllHistory}
                                    title="Delete All History"
                                >
                                    <Trash2 size={12} /> Clear All
                                </button>
                            )}
                        </div>
                        {filteredHistory.length === 0 && (
                            <div className="empty-sidebar">
                                <span>{term ? `Nothing matches “${searchTerm}”` : "No history yet"}</span>
                                {!term && <span className="empty-hint">Requests you send appear here.</span>}
                            </div>
                        )}
                        {filteredHistory.map((item) => (
                            <div
                                key={item.id}
                                className={`history-item ${item.request && activeEndpoint?.request === item.request ? 'active' : ''}`}
                                title={item.url}
                                {...pressable(() => onSelect({
                                    method: item.method,
                                    path: item.url,
                                    summary: `${item.method} ${item.url.replace(/^https?:\/\/[^/]+/, '') || item.url}`,
                                    description: '',
                                    tags: ['History'],
                                    request: item.request,
                                }))}
                            >
                                <button
                                    className="btn-icon danger sm"
                                    onClick={(e) => {
                                        e.stopPropagation();
                                        if (item.id !== undefined && onDeleteHistory) {
                                            onDeleteHistory(item.id);
                                        }
                                    }}
                                    title="Delete History Item"
                                >
                                    <Trash2 size={12} />
                                </button>
                                <div className="history-main">
                                    <span className={`method-badge ${item.method?.toLowerCase() || 'get'}`}>{item.method || 'GET'}</span>
                                    <span className="url-text">{item.url}</span>
                                </div>
                                <div className="history-meta">
                                    <span className={`status-code ${statusClass(item.status)}`}>{item.status || 'ERR'}</span>
                                    <span className="time-text">{item.time}</span>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>
        </div>
    );
}
