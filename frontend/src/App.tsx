import { useState, useEffect } from 'react';
import './App.css';
// @ts-ignore
import { ImportBook, GetBooks, DeleteBook, DetectKindle, SyncToKindle, ReadImageBase64, GetLibrarySettings, ShowInFileManager } from "../wailsjs/go/main/App";
import { EditBookModal, Book } from "./components/EditBookModal";
import { SetupView } from "./components/SetupView";
import { SettingsModal } from "./components/SettingsModal";

interface TransferResult {
    success: boolean;
    message: string;
}

// ... BookCover function ... (omitted to save tokens, I will keep it if tool supports partial replacement well, but here I am replacing big chunks)
function BookCover({ book }: { book: Book }) {
    const [src, setSrc] = useState("");

    useEffect(() => {
        if (book.coverPath) {
            ReadImageBase64(book.coverPath).then(setSrc);
        }
    }, [book.coverPath]);

    if (src) return <img src={src} alt={book.title} style={{ width: '100%', height: '100%', objectFit: 'cover' }} />;

    return (
        <div className="book-cover-placeholder">
            {book.format.toUpperCase()}
        </div>
    );
}

function App() {
    const [books, setBooks] = useState<Book[]>([]);
    const [kindlePath, setKindlePath] = useState<string>("");
    const [statusMsg, setStatusMsg] = useState<string>("");
    const [editingBook, setEditingBook] = useState<Book | null>(null);

    // Config state
    const [libraryPath, setLibraryPath] = useState<string>("");
    const [showSetup, setShowSetup] = useState(false);
    const [showSettings, setShowSettings] = useState(false);
    const [deleteConfirmId, setDeleteConfirmId] = useState<string | null>(null);

    useEffect(() => {
        checkLibraryConfig();
        checkKindle();
        const interval = setInterval(checkKindle, 3000); // Check every 3s
        return () => clearInterval(interval);
    }, []);

    const checkLibraryConfig = async () => {
        try {
            const config = await GetLibrarySettings();
            if (config && config.libraryPath) {
                setLibraryPath(config.libraryPath);
                refreshLibrary();
            } else {
                setShowSetup(true);
            }
        } catch (e) {
            console.error(e);
        }
    };

    const refreshLibrary = async () => {
        try {
            const list = await GetBooks();
            setBooks((list as unknown as Book[]) || []);
        } catch (e) {
            console.error(e);
        }
    };

    const checkKindle = async () => {
        try {
            const path = await DetectKindle();
            setKindlePath(path);
        } catch (e) {
            console.error(e);
        }
    };

    const handleImport = async () => {
        try {
            await ImportBook();
            refreshLibrary();
        } catch (e) {
            console.error(e);
        }
    };

    const handleDeleteClick = (id: string, e: React.MouseEvent) => {
        e.preventDefault();
        e.stopPropagation();
        setDeleteConfirmId(id);
    };

    const confirmDelete = async () => {
        if (!deleteConfirmId) return;

        const id = deleteConfirmId;
        setDeleteConfirmId(null);

        setStatusMsg("正在删除...");
        try {
            await DeleteBook(id);
            await refreshLibrary();
            setStatusMsg("删除成功");
        } catch (e: any) {
            console.error("Delete failed:", e);
            setStatusMsg("删除失败: " + e);
        }
        setTimeout(() => setStatusMsg(""), 3000);
    };

    const handleSync = async (book: Book, e: React.MouseEvent) => {
        e.stopPropagation();
        if (!kindlePath) {
            setStatusMsg("Kindle Not Connected");
            setTimeout(() => setStatusMsg(""), 3000);
            return;
        }

        setStatusMsg(`正在传输 ${book.title}...`);
        try {
            const result = await SyncToKindle(book.id, kindlePath);
            setStatusMsg(result.message);
        } catch (e: any) {
            setStatusMsg("错误: " + e);
        }
        setTimeout(() => setStatusMsg(""), 3000);
    };

    if (showSetup) {
        return <SetupView onComplete={(path) => {
            setShowSetup(false);
            setLibraryPath(path);
            refreshLibrary();
        }} />;
    }

    return (
        <div id="app">
            <div className="sidebar" style={{ display: 'flex', flexDirection: 'column' }}>
                <div style={{ marginBottom: '40px', color: 'white', fontWeight: 'bold', fontSize: '20px', letterSpacing: '1px' }}>
                    Easy2Kindle
                </div>

                <button className="btn" onClick={handleImport}>
                    <span style={{ fontSize: '18px', fontWeight: 'bold' }}>+</span> 导入图书
                </button>

                <div className="status-card">
                    <div className={`status-indicator ${kindlePath ? 'status-connected' : 'status-disconnected'}`}></div>
                    {kindlePath ? "Kindle 已连接" : "未检测到设备"}
                    {kindlePath && <div style={{ fontSize: '10px', marginTop: '5px', opacity: 0.7, wordBreak: 'break-all' }}>{kindlePath}</div>}
                </div>

                {statusMsg && (
                    <div style={{ marginTop: '20px', padding: '10px', background: 'rgba(255,255,255,0.1)', borderRadius: '8px', fontSize: '12px' }}>
                        {statusMsg}
                    </div>
                )}

                <div style={{ flex: 1 }}></div>
                <button className="btn btn-secondary" onClick={() => setShowSettings(true)} style={{ marginTop: '20px' }}>
                    ⚙️ 设置
                </button>
            </div>

            <div className="main-content">
                <h1>我的书库</h1>

                {books.length === 0 ? (
                    <div className="empty-state">
                        <p style={{ fontSize: '18px', marginBottom: '20px' }}>书库是空的</p>
                        <button className="btn btn-secondary" onClick={handleImport}>导入一本电子书</button>
                    </div>
                ) : (
                    <div className="book-grid">
                        {books.map(book => (
                            <div key={book.id} className="book-card" onClick={() => setEditingBook(book)}>
                                <div style={{ flex: 1, overflow: 'hidden', borderRadius: '8px', marginBottom: '12px', background: '#000' }}>
                                    <BookCover book={book} />
                                </div>
                                <div className="book-info">
                                    <h3 title={book.title}>{book.title}</h3>
                                    <p>{book.author || "未知作者"}</p>
                                    <p style={{ fontSize: '10px', opacity: 0.5 }}>{new Date(book.addedAt * 1000).toLocaleDateString()}</p>
                                </div>
                                <div className="book-actions">
                                    <button className="action-btn" onClick={(e) => handleSync(book, e)} title="发送到Kindle">
                                        传输
                                    </button>
                                    <button className="action-btn" onClick={(e) => handleDeleteClick(book.id, e)} title="从列表删除">
                                        删除
                                    </button>
                                    <button className="action-btn" onClick={(e) => { e.stopPropagation(); ShowInFileManager(book.filePath); }} title="打开所在文件夹">
                                        📂
                                    </button>
                                    <button className="action-btn" onClick={(e) => { e.stopPropagation(); setEditingBook(book); }} title="编辑">
                                        编辑
                                    </button>
                                </div>
                            </div>
                        ))}
                    </div>
                )}
            </div>

            {editingBook && (
                <EditBookModal
                    book={editingBook}
                    onClose={() => setEditingBook(null)}
                    onSave={() => {
                        setEditingBook(null);
                        refreshLibrary();
                    }}
                />
            )}

            {showSettings && (
                <SettingsModal
                    currentPath={libraryPath}
                    onClose={() => setShowSettings(false)}
                    onUpdate={(path) => {
                        setLibraryPath(path);
                        refreshLibrary();
                    }}
                />
            )}

            {deleteConfirmId && (
                <div className="modal-overlay">
                    <div className="modal-content" style={{ width: '300px', height: 'auto', minHeight: 'unset' }}>
                        <h2 style={{ fontSize: '18px', marginBottom: '10px' }}>确认删除</h2>
                        <div style={{ marginBottom: '20px', color: '#ccc' }}>确定要删除这本书吗？无法恢复。</div>
                        <div className="modal-actions">
                            <button className="btn btn-text" onClick={() => setDeleteConfirmId(null)}>取消</button>
                            <button className="btn" style={{ background: '#ff4d4d' }} onClick={confirmDelete}>确认删除</button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

export default App;


