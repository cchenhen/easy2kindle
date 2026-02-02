import { useState, useEffect } from 'react';
// @ts-ignore
import { UpdateBook, ImportCover, ReadImageBase64, ReScanChapters, ConvertToEpub, ConvertToMobi } from "../../wailsjs/go/main/App";

const CHAPTER_PATTERNS = [
    { label: "智能识别 (默认)", value: "" },
    { label: "中文标准 (第x章)", value: `^\\s*第[0-9零一二三四五六七八九十百千万]+[章回节卷部]` },
    { label: "规则：第x部分/节", value: `^\\s*第[0-9零一二三四五六七八九十百千万]+[部分节]` },
    { label: "英文标准 (Chapter X)", value: `^\\s*(?i:chapter)\\s+\\d+` },
    { label: "数字序号 (1. 标题)", value: `^\\s*\\d+\\.\\s` },
    { label: "自定义正则", value: "custom_mode" },
];

export interface Book {
    id: string;
    title: string;
    author: string;
    description: string;
    format: string;
    filePath: string;
    addedAt: number;
    coverPath: string;
    chapters?: string[];
    chapterPattern?: string;
}

interface Props {
    book: Book;
    onClose: () => void;
    onSave: () => void;
}

export function EditBookModal({ book, onClose, onSave }: Props) {
    const [title, setTitle] = useState(book.title);
    const [author, setAuthor] = useState(book.author);
    const [desc, setDesc] = useState(book.description || "");
    const [coverPath, setCoverPath] = useState(book.coverPath || "");
    const [coverPreview, setCoverPreview] = useState("");

    // Chapter management state
    const [customRegex, setCustomRegex] = useState(book.chapterPattern || "");
    const [patternPreset, setPatternPreset] = useState(() => {
        const pattern = book.chapterPattern || "";
        // Check if it matches a preset
        const match = CHAPTER_PATTERNS.find(p => p.value === pattern && p.value !== "custom_mode");
        if (match) return match.value;
        if (pattern === "") return ""; // Default 'smart' is empty string value in presets
        return "custom_mode";
    }); // Default to empty (Smart)
    const [isScanning, setIsScanning] = useState(false);
    const [isConverting, setIsConverting] = useState(false);
    const [statusMsg, setStatusMsg] = useState("");
    const [currentChapters, setCurrentChapters] = useState<string[]>(book.chapters || []);

    useEffect(() => {
        loadCover();
    }, [coverPath]);

    const loadCover = async () => {
        if (coverPath) {
            const data = await ReadImageBase64(coverPath);
            setCoverPreview(data);
        }
    };

    const handlePickCover = async () => {
        const newPath = await ImportCover(book.id);
        if (newPath) {
            setCoverPath(newPath);
        }
    };

    const handleReScan = async () => {
        if (isScanning) return;
        setIsScanning(true);
        try {
            const chapters = await ReScanChapters(book.id, customRegex);
            setCurrentChapters(chapters || []);
        } catch (e) {
            console.error("Failed to rescan chapters:", e);
        } finally {
            setIsScanning(false);
        }
    };

    // Debug
    useEffect(() => {
        console.log("EditBookModal book:", book);
        console.log("Chapters:", book.chapters);
    }, [book]);

    const handleSave = async () => {
        // @ts-ignore
        const updated = {
            ...book,
            title,
            author,
            description: desc,
            coverPath,
            chapters: currentChapters, // Use the potentially updated chapters
            chapterPattern: customRegex
        };
        await UpdateBook(updated);
        onSave();
    };

    return (
        <div className="modal-overlay">
            <div className="modal-content">
                <h2>编辑图书</h2>
                <div className="modal-body">
                    <div className="cover-section">
                        <div className="cover-preview-lg">
                            {coverPreview ? <img src={coverPreview} alt="Cover" /> : <div className="placeholder">无封面</div>}
                        </div>
                        <button className="btn btn-sm btn-secondary" onClick={handlePickCover} style={{ marginTop: '10px' }}>更换封面</button>
                    </div>
                    <div className="form-section">
                        <div className="form-group">
                            <label>标题</label>
                            <input className="input" value={title} onChange={e => setTitle(e.target.value)} />
                        </div>
                        <div className="form-group">
                            <label>作者</label>
                            <input className="input" value={author} onChange={e => setAuthor(e.target.value)} />
                        </div>
                        <div className="form-group">
                            <label>简介</label>
                            <textarea className="input textarea" value={desc} onChange={e => setDesc(e.target.value)} rows={6} />
                        </div>
                        <div className="form-group">
                            <label>章节管理</label>
                            {['txt', 'epub'].includes(book.format) && (
                                <div style={{ marginBottom: '8px' }}>
                                    <div style={{ display: 'flex', gap: '8px', marginBottom: '8px' }}>
                                        {book.format === 'txt' && (
                                            <select
                                                className="input"
                                                value={patternPreset}
                                                onChange={(e) => {
                                                    const val = e.target.value;
                                                    setPatternPreset(val);
                                                    if (val !== 'custom_mode') {
                                                        setCustomRegex(val);
                                                    }
                                                }}
                                                style={{ flex: 1 }}
                                            >
                                                {CHAPTER_PATTERNS.map(p => (
                                                    <option key={p.label} value={p.value}>{p.label}</option>
                                                ))}
                                            </select>
                                        )}
                                        <button className="btn btn-sm btn-secondary" onClick={handleReScan} disabled={isScanning}>
                                            {isScanning ? '扫描中...' : (book.format === 'txt' ? '重新识别' : '重新读取')}
                                        </button>
                                    </div>

                                    {book.format === 'txt' && (patternPreset === 'custom_mode' || (patternPreset !== "" && customRegex !== patternPreset)) && (
                                        <input
                                            className="input"
                                            style={{ width: '100%', marginTop: '4px' }}
                                            placeholder="输入正则表达式 (Go Syntax)"
                                            value={customRegex}
                                            onChange={e => {
                                                setCustomRegex(e.target.value);
                                                setPatternPreset('custom_mode');
                                            }}
                                        />
                                    )}
                                    {book.format === 'txt' && patternPreset === "" && customRegex === "" && (
                                        <div style={{ fontSize: '0.8em', color: '#888', marginTop: '4px' }}>
                                            默认模式会自动识别常见的“第X章”、“Chapter X”等格式。
                                        </div>
                                    )}
                                </div>
                            )}
                            <div className="chapter-list">
                                {currentChapters && currentChapters.length > 0 ? (
                                    currentChapters.map((chap, idx) => (
                                        <div key={idx} className="chapter-item">{chap}</div>
                                    ))
                                ) : (
                                    <div className="chapter-item" style={{ fontStyle: 'italic', opacity: 0.5 }}>
                                        {['txt', 'epub'].includes(book.format) ? '未检测到章节' : '此格式暂不支持章节解析'}
                                    </div>
                                )}
                            </div>
                        </div>
                    </div>
                </div>
                <div className="modal-actions">
                    {book.format === 'txt' && (
                        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                            <button className="btn btn-secondary" onClick={async () => {
                                if (isConverting) return;
                                setIsConverting(true);
                                setStatusMsg("正在保存并转换 EPUB...");
                                try {
                                    // Make sure we save any edits (like cover) first
                                    const updated = {
                                        ...book,
                                        title,
                                        author,
                                        description: desc,
                                        coverPath,
                                        chapters: currentChapters,
                                        chapterPattern: customRegex
                                    };
                                    await UpdateBook(updated);

                                    setStatusMsg("转换 EPUB 中...");
                                    await ConvertToEpub(book.id, customRegex);
                                    setStatusMsg("EPUB 转换成功！");
                                    setTimeout(() => {
                                        alert("转换成功！已添加到书库。");
                                        onSave(); // Trigger library refresh
                                    }, 500);
                                } catch (e) {
                                    setStatusMsg("转换失败");
                                    console.error(e);
                                    alert("转换失败: " + e);
                                } finally {
                                    setIsConverting(false);
                                }
                            }} disabled={isConverting}>
                                {isConverting ? '处理中...' : '转为 EPUB'}
                            </button>
                            <button className="btn btn-secondary" onClick={async () => {
                                if (isConverting) return;
                                setIsConverting(true);
                                setStatusMsg("正在保存并转换 MOBI...");
                                try {
                                    const updated = {
                                        ...book,
                                        title,
                                        author,
                                        description: desc,
                                        coverPath,
                                        chapters: currentChapters,
                                        chapterPattern: customRegex
                                    };
                                    await UpdateBook(updated);

                                    setStatusMsg("转换 MOBI 中...");
                                    await ConvertToMobi(book.id, customRegex);
                                    setStatusMsg("MOBI 转换成功！");
                                    setTimeout(() => {
                                        alert("转换成功！已添加到书库。");
                                        onSave();
                                    }, 500);
                                } catch (e) {
                                    setStatusMsg("转换失败");
                                    console.error(e);
                                    alert("转换失败: " + e);
                                } finally {
                                    setIsConverting(false);
                                }
                            }} disabled={isConverting}>
                                {isConverting ? '处理中...' : '转为 MOBI'}
                            </button>
                            {statusMsg && <span style={{ fontSize: '0.9em', color: statusMsg.includes('失败') ? '#ff4d4d' : '#4dff4d' }}>{statusMsg}</span>}
                        </div>
                    )}
                    <div style={{ flex: 1 }}></div>
                    <button className="btn btn-text" onClick={onClose}>取消</button>
                    <button className="btn" onClick={handleSave}>保存</button>
                </div>
            </div>
        </div>
    );
}
