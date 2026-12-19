import { Trash2, Plus, Paperclip } from "lucide-react";
import { KeyValueItem } from "../../types";
import { SelectFile } from "../../../wailsjs/go/main/App";

interface KeyValueEditorProps {
    items: KeyValueItem[];
    onChange: (items: KeyValueItem[]) => void;
    title?: string;
    allowFileUpload?: boolean;
}

export const newRow = (): KeyValueItem => ({
    id: crypto.randomUUID(),
    key: "",
    value: "",
    description: "",
    enabled: true,
    isFile: false,
});

const fileName = (path: string) => path.split(/[\\/]/).pop() || path;

export function KeyValueEditor({ items, onChange, title, allowFileUpload }: KeyValueEditorProps) {
    const handleUpdate = (id: string, field: keyof KeyValueItem, value: string | boolean) => {
        const next = items.map(item => (item.id === id ? { ...item, [field]: value } : item));
        // Keep one blank row at the end, added in the same update so the edit isn't lost.
        const last = next[next.length - 1];
        if (!last || last.key || last.value) next.push(newRow());
        onChange(next);
    };

    const handlePickFile = async (id: string) => {
        try {
            // Native dialog: the backend needs a real path to read the file from.
            const path = await SelectFile();
            if (path) handleUpdate(id, "value", path);
        } catch (err) {
            console.error("File selection failed:", err);
        }
    };

    const removeItem = (id: string) => {
        const next = items.filter(item => item.id !== id);
        onChange(next.length ? next : [newRow()]);
    };

    return (
        <div className="key-value-editor">
            {title && <h4 className="editor-title">{title}</h4>}
            <div className="kv-table">
                <div className={`kv-header ${allowFileUpload ? "with-file-upload" : ""}`}>
                    <div className="kv-col-check"></div>
                    <div className="kv-col">Key</div>
                    {allowFileUpload && <div className="kv-col-type">Type</div>}
                    <div className="kv-col">Value</div>
                    <div className="kv-col">Description</div>
                    <div className="kv-col-action"></div>
                </div>
                {items.map((item, i) => {
                    const isPlaceholderRow = i === items.length - 1 && !item.key && !item.value;
                    return (
                        <div key={item.id} className={`kv-row ${!item.enabled ? "disabled" : ""} ${allowFileUpload ? "with-file-upload" : ""}`}>
                            <div className="kv-col-check">
                                <input
                                    type="checkbox"
                                    aria-label="Enabled"
                                    checked={item.enabled}
                                    onChange={e => handleUpdate(item.id, "enabled", e.target.checked)}
                                />
                            </div>
                            <div className="kv-col">
                                <input
                                    placeholder="Key"
                                    aria-label="Key"
                                    value={item.key}
                                    onChange={e => handleUpdate(item.id, "key", e.target.value)}
                                />
                            </div>
                            {allowFileUpload && (
                                <div className="kv-col-type">
                                    <select
                                        className="file-text-picker"
                                        aria-label="Value type"
                                        value={item.isFile ? "file" : "text"}
                                        onChange={e => {
                                            const isFile = e.target.value === "file";
                                            onChange(items.map(it => (it.id === item.id ? { ...it, isFile, value: "" } : it)));
                                        }}
                                    >
                                        <option value="text">Text</option>
                                        <option value="file">File</option>
                                    </select>
                                </div>
                            )}
                            <div className="kv-col">
                                {allowFileUpload && item.isFile ? (
                                    <div className="file-pick" title={item.value || undefined}>
                                        <button type="button" className="btn-text sm" onClick={() => handlePickFile(item.id)}>
                                            <Paperclip size={12} /> {item.value ? "Change" : "Choose file"}
                                        </button>
                                        <span className={`file-name ${item.value ? "set" : ""}`}>
                                            {item.value ? fileName(item.value) : "No file selected"}
                                        </span>
                                    </div>
                                ) : (
                                    <input
                                        placeholder="Value"
                                        aria-label="Value"
                                        value={item.value}
                                        onChange={e => handleUpdate(item.id, "value", e.target.value)}
                                    />
                                )}
                            </div>
                            <div className="kv-col">
                                <input
                                    placeholder="Description"
                                    aria-label="Description"
                                    value={item.description || ""}
                                    onChange={e => handleUpdate(item.id, "description", e.target.value)}
                                />
                            </div>
                            <div className="kv-col-action">
                                {!isPlaceholderRow && (
                                    <button className="btn-icon danger" onClick={() => removeItem(item.id)} aria-label="Remove row" title="Remove row">
                                        <Trash2 size={14} />
                                    </button>
                                )}
                            </div>
                        </div>
                    );
                })}
            </div>
            <button className="btn-text" onClick={() => onChange([...items, newRow()])}>
                <Plus size={14} /> Add new
            </button>
        </div>
    );
}
