import { useState, useRef } from 'react';
import type { GameState, MyRole } from '../types/game';

export const useAvalon = (url: string) => {
    const [gameState, setGameState] = useState<GameState | null>(null);
    const [myRole, setMyRole] = useState<MyRole | null>(null);
    const ws = useRef<WebSocket | null>(null);

    const connect = (room: string, name: string) => {
        // ถ้ามีสายเดิมอยู่ให้ปิดก่อน
        if (ws.current) ws.current.close();

        ws.current = new WebSocket(url);

        ws.current.onopen = () => {
            console.log("✅ WebSocket Connected!");
            // ส่งข้อมูล Join เมื่อเชื่อมต่อสำเร็จเท่านั้น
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
            console.log("🔌 WebSocket Disconnected");
        };
    };

    const start = (room: string) => {
        if (ws.current?.readyState === WebSocket.OPEN) {
            ws.current.send(JSON.stringify({ action: "start", room }));
        } else {
            console.error("Cannot start: WebSocket is not open");
        }
    };

    return { gameState, myRole, connect, start, ws };
};