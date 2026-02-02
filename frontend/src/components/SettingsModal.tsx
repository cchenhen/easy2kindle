import { useState } from 'react';
// @ts-ignore
import { SelectLibraryPath, SetLibraryPath } from "../../wailsjs/go/main/App";

interface Props {
    currentPath: string;
    onClose: () => void;
    onUpdate: (newPath: string) => void;
}

export function SettingsModal({ currentPath, onClose, onUpdate }: Props) {
    const [moveData, setMoveData] = useState(true);
    const [loading, setLoading] = useState(false);

    const handleChangeParams = async () => {
        const path = await SelectLibraryPath();
        if (path) {
            setLoading(true);
            try {
                await SetLibraryPath(path, moveData);
                onUpdate(path);
                onClose();
            } catch (e) {
                alert("设置失败: " + e);
            } finally {
                setLoading(false);
            }
        }
    }

    return (
        <div className="modal-overlay" onClick={onClose}>
            <div className="modal-content" onClick={e => e.stopPropagation()} style={{ maxWidth: '500px' }}>
                <h2>设置</h2>

                <div style={{ marginBottom: '20px', marginTop: '20px' }}>
                    <label style={{ display: 'block', marginBottom: '8px', opacity: 0.8 }}>当前书库位置:</label>
                    <div style={{
                        padding: '12px',
                        background: 'rgba(255,255,255,0.05)',
                        borderRadius: '6px',
                        wordBreak: 'break-all',
                        border: '1px solid rgba(255,255,255,0.1)'
                    }}>
                        {currentPath || "未设置"}
                    </div>
                </div>

                <div style={{ marginBottom: '30px' }}>
                    <div style={{ display: 'flex', alignItems: 'center' }}>
                        <input
                            type="checkbox"
                            id="moveData"
                            checked={moveData}
                            onChange={e => setMoveData(e.target.checked)}
                            style={{ marginRight: '10px', width: '18px', height: '18px' }}
                        />
                        <label htmlFor="moveData" style={{ cursor: 'pointer', opacity: 0.9 }}>
                            迁移现有数据到新位置
                        </label>
                    </div>
                    <p style={{ margin: '8px 0 0 28px', fontSize: '12px', opacity: 0.5 }}>
                        如果选中，当前书库中的电子书和封面将被移动到新选定的文件夹中。
                    </p>
                </div>

                <div className="modal-actions">
                    <button className="btn btn-secondary" onClick={onClose} disabled={loading}>关闭</button>
                    <button className="btn" onClick={handleChangeParams} disabled={loading}>
                        {loading ? "正在处理..." : "更改位置"}
                    </button>
                </div>
            </div>
        </div>
    );
}
