import { useState, useRef, useCallback } from 'react';
import type { GameState, MyRole } from '../types/game';

export const useAvalon = (url: string) => {
    const [gameState, setGameState] = useState<GameState | null>(null);
    const [myRole, setMyRole] = useState<MyRole | null>(null);
    const [isConnected, setIsConnected] = useState(false);
    const ws = useRef<WebSocket | null>(null);
    const reconnectTimeout = useRef<ReturnType<typeof setTimeout> | null>(null);
    const currentRoom = useRef('');
    const currentName = useRef('');

    const connect = useCallback((room: string, name: string) => {
        currentRoom.current = room;
        currentName.current = name;

        if (reconnectTimeout.current) {
            clearTimeout(reconnectTimeout.current);
            reconnectTimeout.current = null;
        }

        if (ws.current) {
            ws.current.onclose = null;
            ws.current.close();
        }

        ws.current = new WebSocket(url);

        ws.current.onopen = () => {
            console.log("✅ WebSocket Connected!");
            setIsConnected(true);
            const joinMsg = JSON.stringify({ action: "join", room, name });
            ws.current?.send(joinMsg);
        };

        ws.current.onmessage = (e) => {
            const msg = JSON.parse(e.data);
            console.log("📩 Received:", msg);

            if (msg.action === "update_state") {
                setGameState(msg.data);
            }
            if (msg.action === "game_started") {
                setMyRole({
                    role: msg.your_role,
                    role_desc: msg.your_role_desc,
                    alignment: msg.side,
                    known_players: msg.known_players ?? [],
                });
            }
        };

        ws.current.onerror = (err) => {
            console.error("❌ WebSocket Error:", err);
        };

        ws.current.onclose = () => {
            console.log("🔌 Disconnected — reconnecting in 3s...");
            setIsConnected(false);
            reconnectTimeout.current = setTimeout(() => {
                if (currentRoom.current && currentName.current) {
                    connect(currentRoom.current, currentName.current);
                }
            }, 3000);
        };
    }, [url]);

    const start = (room: string) => {
        if (ws.current?.readyState === WebSocket.OPEN) {
            ws.current.send(JSON.stringify({ action: "start", room }));
        }
    };

    return { gameState, myRole, isConnected, connect, start, ws };
};