import { useState, useEffect } from 'react';
import axios from 'axios';
import { RefreshCw, Award, AlertTriangle } from 'lucide-react';
import { motion, AnimatePresence } from 'framer-motion';

// API Configuration
const API_BASE = '/api';

// Piece definitions
const PIECE_TYPES = {
  EMPTY: 0,
  KING: 1,
  ADVISER: 2,
  ELEPHANT: 3,
  HORSE: 4,
  CHARIOT: 5,
  CANNON: 6,
  SOLDIER: 7,
};

const SIDES = {
  EMPTY: 0,
  RED: 1,
  BLACK: 2,
};

const PIECE_NAMES: Record<number, Record<number, string>> = {
  [SIDES.RED]: {
    [PIECE_TYPES.KING]: '帅',
    [PIECE_TYPES.ADVISER]: '仕',
    [PIECE_TYPES.ELEPHANT]: '相',
    [PIECE_TYPES.HORSE]: '傌',
    [PIECE_TYPES.CHARIOT]: '俥',
    [PIECE_TYPES.CANNON]: '炮',
    [PIECE_TYPES.SOLDIER]: '兵',
  },
  [SIDES.BLACK]: {
    [PIECE_TYPES.KING]: '将',
    [PIECE_TYPES.ADVISER]: '士',
    [PIECE_TYPES.ELEPHANT]: '象',
    [PIECE_TYPES.HORSE]: '马',
    [PIECE_TYPES.CHARIOT]: '车',
    [PIECE_TYPES.CANNON]: '砲',
    [PIECE_TYPES.SOLDIER]: '卒',
  },
};

interface Piece {
  Type: number;
  Side: number;
}

interface Game {
  ID: number;
  board: string;
  status: string;
  turn: number;
  winner: number;
}

function App() {
  const [game, setGame] = useState<Game | null>(null);
  const [board, setBoard] = useState<Piece[][]>([]);
  const [selected, setSelected] = useState<{ x: number; y: number } | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    startNewGame();
  }, []);

  const startNewGame = async () => {
    try {
      setLoading(true);
      const res = await axios.post(`${API_BASE}/games`);
      setGame(res.data);
      setBoard(JSON.parse(res.data.board));
      setSelected(null);
      setError(null);
    } catch (err) {
      setError('无法创建新游戏，请检查后端状态');
    } finally {
      setLoading(false);
    }
  };

  const handleCellClick = async (x: number, y: number) => {
    if (!game || game.status !== 'playing' || loading) return;

    if (selected) {
      if (selected.x === x && selected.y === y) {
        setSelected(null);
        return;
      }

      // Check if clicking same side piece
      const targetPiece = board[y][x];
      if (targetPiece.Side === SIDES.RED) {
        setSelected({ x, y });
        return;
      }

      // Try making move
      const move = { FromX: selected.x, FromY: selected.y, ToX: x, ToY: y };
      try {
        setLoading(true);
        const res = await axios.post(`${API_BASE}/games/${game.ID}/move`, move);
        setGame(res.data);
        setBoard(JSON.parse(res.data.board));
        setSelected(null);
      } catch (err: any) {
        const errorMsg = err.response?.data?.error || '无效的走法';
        setError(errorMsg);
        setSelected(null);
      } finally {
        setLoading(false);
      }
    } else {
      const piece = board[y][x];
      if (piece.Side === SIDES.RED) {
        setSelected({ x, y });
      }
    }
  };

  if (loading && !game) {
    return (
      <div className="flex flex-col items-center justify-center min-h-screen bg-neutral-900 text-white">
        <div className="w-16 h-16 border-4 border-blue-500 border-t-transparent rounded-full animate-spin"></div>
        <p className="mt-4 text-xl">正在加载棋盘...</p>
      </div>
    );
  }

  return (
    <div className="flex flex-col items-center justify-center min-h-screen bg-stone-100 p-8 font-sans">
      <div className="max-w-4xl w-full grid grid-cols-1 lg:grid-cols-3 gap-8 items-start">

        {/* Left Panel: Status */}
        <div className="bg-white p-6 rounded-2xl shadow-xl border border-stone-200">
          <h1 className="text-3xl font-bold text-stone-800 mb-6 flex items-center gap-2">
            <span className="text-red-600">中国</span>象棋
          </h1>

          <div className="space-y-4">
            <div className={`p-4 rounded-xl border-2 transition-all ${game?.status === 'playing' ? 'border-orange-200 bg-orange-50' : 'border-gray-200 bg-gray-50'}`}>
              <div className="text-sm text-stone-500 font-medium">当前状态</div>
              <div className="text-xl font-bold text-stone-800 uppercase tracking-tight">
                {game?.status === 'playing' ? (game.turn === SIDES.RED ? '🔴 红方走棋' : '⚫ 黑方走棋') : '棋局已结束'}
              </div>
            </div>

            {game?.status === 'finished' && (
              <motion.div
                initial={{ scale: 0.9, opacity: 0 }}
                animate={{ scale: 1, opacity: 1 }}
                className="p-4 rounded-xl bg-green-100 border-2 border-green-200 flex items-center gap-3"
              >
                <Award className="text-green-600 w-8 h-8" />
                <div>
                  <div className="text-sm text-green-700 font-medium">获胜者</div>
                  <div className="text-xl font-black text-green-800">
                    {game.winner === SIDES.RED ? '红方' : '黑方'} 胜利！
                  </div>
                </div>
              </motion.div>
            )}

            {error && (
              <div className="p-4 rounded-xl bg-red-50 border-2 border-red-100 flex items-center gap-3 text-red-600">
                <AlertTriangle className="w-5 h-5 flex-shrink-0" />
                <p className="text-sm font-medium">{error}</p>
              </div>
            )}
          </div>

          <div className="mt-8 space-y-3">
            <button
              onClick={startNewGame}
              className="w-full flex items-center justify-center gap-2 bg-stone-800 hover:bg-stone-900 text-white py-3 rounded-xl transition-all shadow-lg active:scale-95 disabled:opacity-50"
              disabled={loading}
            >
              <RefreshCw className={`w-5 h-5 ${loading ? 'animate-spin' : ''}`} />
              开新局
            </button>

          </div>

          <div className="mt-12 p-4 bg-stone-50 rounded-xl">
            <h3 className="text-xs font-bold text-stone-400 uppercase tracking-widest mb-2">人机对战</h3>
            <p className="text-sm text-stone-500 leading-relaxed">
              欢迎来到经典象棋！红方先手由您控制，黑方由 AI 电脑智能决策。
            </p>
          </div>
        </div>

        {/* Center: Board */}
        <div className="lg:col-span-2 flex justify-center">
          <div className="chess-board p-4 border-[12px] border-[#8d6e63] shadow-2xl">
            {/* Grid background */}
            <div className="relative border-2 border-black" style={{ width: '504px', height: '600px' }}>
              {/* River */}
              <div className="absolute top-[270px] left-0 right-0 h-[60px] bg-[#f3e5ab] text-stone-500 flex items-center justify-around font-serif italic text-2xl z-0 pointer-events-none border-y border-black">
                <span>楚 河</span>
                <span>漢 界</span>
              </div>

              {/* Cells */}
              <div className="grid grid-cols-9 grid-rows-10 relative z-10 w-full h-full">
                {board.map((row, y) => (
                  row.map((piece, x) => (
                    <div
                      key={`${x}-${y}`}
                      className={`chess-cell w-[56px] h-[60px] ${selected?.x === x && selected?.y === y ? 'selected' : ''}`}
                      onClick={() => handleCellClick(x, y)}
                    >
                      <AnimatePresence>
                        {piece.Type !== PIECE_TYPES.EMPTY && (
                          <motion.div
                            initial={{ scale: 0.5, opacity: 0 }}
                            animate={{ scale: 1, opacity: 1 }}
                            exit={{ scale: 0.5, opacity: 0 }}
                            className={`piece ${piece.Side === SIDES.BLACK ? 'piece-black' : ''}`}
                          >
                            {PIECE_NAMES[piece.Side][piece.Type]}
                          </motion.div>
                        )}
                      </AnimatePresence>
                    </div>
                  ))
                ))}
              </div>

              {/* Board Lines */}
              <svg className="absolute inset-0 pointer-events-none w-full h-full" style={{ zIndex: 5 }}>
                {/* Horizontal lines */}
                {[...Array(10)].map((_, i) => (
                  <line key={`h-${i}`} x1="28" y1={30 + i * 60} x2="476" y2={30 + i * 60} stroke="black" strokeWidth="1" />
                ))}
                {/* Vertical lines */}
                {[...Array(9)].map((_, i) => (
                  <line
                    key={`v-${i}`}
                    x1={28 + i * 56}
                    y1="30"
                    x2={28 + i * 56}
                    y2={30 + (i === 0 || i === 8 ? 540 : 240)}
                    stroke="black" strokeWidth="1"
                  />
                ))}
                {[...Array(9)].map((_, i) => (
                  <line
                    key={`v2-${i}`}
                    x1={28 + i * 56}
                    y1={30 + 300}
                    x2={28 + i * 56}
                    y2={30 + (i === 0 || i === 8 ? 540 : 540)}
                    stroke="black" strokeWidth="1"
                  />
                ))}
                {/* Palaces (X marks) */}
                <line x1={28 + 3 * 56} y1="30" x2={28 + 5 * 56} y2={30 + 120} stroke="black" strokeWidth="1" />
                <line x1={28 + 5 * 56} y1="30" x2={28 + 3 * 56} y2={30 + 120} stroke="black" strokeWidth="1" />
                <line x1={28 + 3 * 56} y1={30 + 420} x2={28 + 5 * 56} y2={30 + 540} stroke="black" strokeWidth="1" />
                <line x1={28 + 5 * 56} y1={30 + 420} x2={28 + 3 * 56} y2={30 + 540} stroke="black" strokeWidth="1" />
              </svg>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;
