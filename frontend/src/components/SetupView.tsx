import { useState } from 'react';
// @ts-ignore
import { SelectLibraryPath, SetLibraryPath } from "../../wailsjs/go/main/App";

interface Props {
    onComplete: (path: string) => void;
}

export function SetupView({ onComplete }: Props) {
    const [loading, setLoading] = useState(false);

    const handleSelect = async () => {
        try {
            const path = await SelectLibraryPath();
            if (path) {
                setLoading(true);
                // First time setup, moveData is false (or true, doesn't matter as source is empty, but false is safer)
                await SetLibraryPath(path, false);
                onComplete(path);
            }
        } catch (e) {
            console.error(e);
            alert("设置失败: " + e);
        } finally {
            setLoading(false);
        }
    };

    return (
        <div style={{
            position: 'fixed', top: 0, left: 0, right: 0, bottom: 0,
            background: '#222', color: 'white', display: 'flex', flexDirection: 'column',
            justifyContent: 'center', alignItems: 'center', zIndex: 1000
        }}>
            <h1>欢迎使用 Easy2Kindle</h1>
            <p style={{ marginBottom: '30px', opacity: 0.8 }}>请选择一个文件夹作为您的电子书库保存位置。</p>

            <button className="btn" onClick={handleSelect} disabled={loading} style={{ fontSize: '18px', padding: '12px 24px' }}>
                {loading ? "正在设置..." : "选择书库文件夹"}
            </button>
        </div>
    );
}
