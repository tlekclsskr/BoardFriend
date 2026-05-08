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
        // เก็บไว้สำหรับ reconnect
        currentRoom.current = room;
        currentName.current = name;

        // ยกเลิก reconnect timer เดิม
        if (reconnectTimeout.current) {
            clearTimeout(reconnectTimeout.current);
            reconnectTimeout.current = null;
        }

        // ปิด connection เดิม
        if (ws.current) {
            ws.current.onclose = null; // ป้องกัน reconnect loop
            ws.current.close();
        }

        ws.current = new WebSocket(url);

        ws.current.onopen = () => {
            console.log("✅ WebSocket Connected!");
            setIsConnected(true);
            const joinMsg = JSON.stringify({ action: "join", room, name });
            ws.current?.send(joinMsg);
            console.log("📤 Sent Join Message:", joinMsg);
        };

        ws.current.onmessage = (e) => {
            const msg = JSON.parse(e.data);
            console.log("📩 Received from Server:", msg);

            if (msg.action === "update_state") {
                setGameState(msg.data);
            }
            if (msg.action === "game_started") {
                setMyRole({ role: msg.your_role, alignment: msg.side });
            }
        };

        ws.current.onerror = (err) => {
            console.error("❌ WebSocket Error:", err);
        };

        ws.current.onclose = () => {
            console.log("🔌 WebSocket Disconnected — reconnecting in 3s...");
            setIsConnected(false);

            // Auto-reconnect
            reconnectTimeout.current = setTimeout(() => {
                if (currentRoom.current && currentName.current) {
                    console.log("🔄 Attempting reconnect...");
                    connect(currentRoom.current, currentName.current);
                }
            }, 3000);
        };
    }, [url]);

    const start = (room: string) => {
        if (ws.current?.readyState === WebSocket.OPEN) {
            ws.current.send(JSON.stringify({ action: "start", room }));
        } else {
            console.error("Cannot start: WebSocket is not open");
        }
    };

    return { gameState, myRole, isConnected, connect, start, ws };
};