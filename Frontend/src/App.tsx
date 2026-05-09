import { useState, useEffect } from 'react';
import { useAvalon } from './hooks/useAvalon';

function App() {
  const [name, setName] = useState('');
  const [room, setRoom] = useState('');
  const [isJoined, setIsJoined] = useState(false);
  const [selectedTeam, setSelectedTeam] = useState<string[]>([]);
  const [missionVoted, setMissionVoted] = useState<boolean | null>(null);
  const [hasVoted, setHasVoted] = useState(false);

  const { gameState, myRole, isConnected, error, revealedRoles, connect, start, ws } = useAvalon('ws://localhost:8000/ws');

  useEffect(() => {
    setSelectedTeam([]);
    setMissionVoted(null);
    setHasVoted(false);
  }, [gameState?.phase, gameState?.current_round]);

  // ถ้า server ส่ง error กลับมา ให้กลับไปหน้า join
  useEffect(() => {
    if (error) {
      setIsJoined(false);
    }
  }, [error]);

  const sendVote = (isApprove: boolean) => {
    if (ws.current?.readyState === WebSocket.OPEN && !hasVoted) {
      ws.current.send(JSON.stringify({
        action: "vote",
        room: gameState?.room_id || room,
        vote: isApprove
      }));
      setHasVoted(true);
    }
  };

  const sendMissionVote = (isSuccess: boolean) => {
    if (ws.current?.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify({
        action: "mission_vote",
        room: gameState?.room_id || room,
        vote: isSuccess
      }));
      setMissionVoted(isSuccess);
    }
  };

  const sendNextRound = () => {
    if (ws.current?.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify({
        action: "next_round",
        room: gameState?.room_id || room,
      }));
    }
  };

  const sendAssassinate = (targetId: string) => {
    if (ws.current?.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify({
        action: "assassinate",
        room: gameState?.room_id || room,
        target_id: targetId
      }));
    }
  };

  const handleSelectPlayer = (playerId: string, isChecked: boolean) => {
    const required = gameState?.required_players ?? 0;
    if (isChecked) {
      if (selectedTeam.length < required) {
        setSelectedTeam(prev => [...prev, playerId]);
      }
    } else {
      setSelectedTeam(prev => prev.filter(id => id !== playerId));
    }
  };

  const proposeTeam = (team: string[]) => {
    if (ws.current?.readyState === WebSocket.OPEN) {
      ws.current.send(JSON.stringify({
        action: "propose_team",
        room: gameState?.room_id || room,
        player_ids: team
      }));
    }
  };

  // ตรวจว่าตัวเองเป็น host (คนแรกในห้อง) หรือเปล่า
  const isHost = gameState?.player_order?.[0] === name;

  if (!isJoined) {
    return (
      <div className="flex flex-col items-center justify-center h-screen gap-6 bg-slate-950 text-white">
        <h1 className="text-5xl font-black text-transparent bg-clip-text bg-linear-to-r from-blue-400 to-indigo-600 italic tracking-tighter">
          AVALON
        </h1>
        <div className="bg-slate-900 p-8 rounded-2xl border border-slate-800 shadow-2xl w-80">
          {/* Error message */}
          {error && (
            <div className="mb-4 bg-rose-500/10 border border-rose-500/30 rounded-xl p-3">
              <p className="text-rose-400 text-sm font-bold text-center">{error}</p>
            </div>
          )}
          <input
            className="w-full bg-slate-800 p-3 rounded-lg border border-slate-700 mb-4 focus:ring-2 focus:ring-blue-500 outline-none"
            placeholder="Your Name"
            onChange={e => setName(e.target.value)}
          />
          <input
            className="w-full bg-slate-800 p-3 rounded-lg border border-slate-700 mb-6 focus:ring-2 focus:ring-blue-500 outline-none"
            placeholder="Room ID"
            onChange={e => setRoom(e.target.value)}
          />
          <button
            className="w-full bg-blue-600 hover:bg-blue-500 py-3 rounded-lg font-bold transition-transform active:scale-95 shadow-lg shadow-blue-900/20"
            onClick={() => { connect(room, name); setIsJoined(true); }}>
            Join Game
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="p-4 max-w-lg mx-auto min-h-screen text-slate-200 font-sans">

      {/* Connection Status Banner */}
      {!isConnected && (
        <div className="mb-4 bg-rose-500/10 border border-rose-500/30 rounded-xl p-3 flex items-center gap-3">
          <div className="w-2 h-2 rounded-full bg-rose-500 animate-pulse" />
          <p className="text-rose-400 text-sm font-bold">Disconnected — reconnecting...</p>
        </div>
      )}

      {/* Header & Scoreboard */}
      <div className="mb-6 space-y-4">
        <div className="flex justify-between items-center bg-slate-900/50 p-4 rounded-2xl border border-slate-800">
          <div className="text-center">
            <p className="text-[10px] text-blue-400 font-black uppercase tracking-widest">Good</p>
            <p className="text-2xl font-black">{gameState?.good_score ?? 0}</p>
          </div>

          <div className="flex gap-2">
            {[1, 2, 3, 4, 5].map((m) => {
              const result = gameState?.mission_history?.find(h => h.round === m);
              return (
                <div key={m} className={`w-8 h-8 rounded-full border-2 flex items-center justify-center text-xs font-bold transition-all
                  ${result
                    ? result.success
                      ? 'bg-blue-600 border-blue-400 text-white'
                      : 'bg-rose-600 border-rose-400 text-white'
                    : m === (gameState?.current_round ?? 0)
                      ? 'scale-110 border-yellow-500 border-dashed text-yellow-500'
                      : 'opacity-40 border-dashed border-slate-700 text-slate-600'}`}>
                  {result ? (result.success ? '✓' : '✗') : m}
                </div>
              );
            })}
          </div>

          <div className="text-center">
            <p className="text-[10px] text-rose-500 font-black uppercase tracking-widest">Evil</p>
            <p className="text-2xl font-black">{gameState?.evil_score ?? 0}</p>
          </div>
        </div>

        <div className="flex justify-between items-center px-2">
          <div className="flex items-center gap-2">
            <span className="text-[10px] text-slate-500 font-bold uppercase">Vote Track:</span>
            <div className="flex gap-1">
              {[...Array(5)].map((_, i) => (
                <div key={i} className={`h-2 w-4 rounded-full transition-all ${i < (gameState?.vote_track || 0) ? 'bg-rose-500 animate-pulse' : 'bg-slate-800'}`} />
              ))}
            </div>
          </div>
          <span className="text-[10px] font-mono bg-yellow-500/10 px-2 py-1 rounded text-yellow-500 border border-yellow-500/20 uppercase font-bold">
            {gameState?.phase || '...'}
          </span>
        </div>
      </div>

      {/* 1. LOBBY */}
      {gameState?.phase === "LOBBY" && (
        <div className="bg-slate-900 p-6 rounded-2xl border border-slate-800 shadow-xl">
          <h3 className="mb-4 font-bold text-slate-400 flex justify-between uppercase text-[10px] tracking-widest">
            <span>Waiting for Players</span>
            <span>{gameState.player_order.length} / 10</span>
          </h3>
          <div className="space-y-2">
            {gameState.player_order.map(id => {
              const p = gameState.players[id];
              const isFirst = gameState.player_order[0] === id;
              return (
                <div key={id} className={`p-3 bg-slate-800/50 rounded-xl border border-slate-800 flex justify-between items-center transition-opacity ${!p?.is_connected ? 'opacity-40' : ''}`}>
                  <div className="flex items-center gap-2">
                    <div className={`w-2 h-2 rounded-full ${p?.is_connected ? 'bg-emerald-500' : 'bg-slate-600'}`} />
                    <span className="font-bold">{p?.name}</span>
                  </div>
                  <div className="flex gap-2 items-center">
                    {isFirst && <span className="text-[8px] bg-yellow-500 text-black px-2 py-0.5 rounded-full font-black">HOST</span>}
                    {!p?.is_connected && <span className="text-[8px] bg-slate-700 px-2 py-0.5 rounded-full text-slate-400 font-black">OFFLINE</span>}
                    {id === name && <span className="text-[8px] bg-blue-500 px-2 py-0.5 rounded-full font-black">YOU</span>}
                  </div>
                </div>
              );
            })}
          </div>

          {/* เฉพาะ host เห็นปุ่ม start */}
          {isHost ? (
            <button
              className="mt-8 w-full bg-rose-600 hover:bg-rose-500 disabled:bg-slate-800 disabled:text-slate-600 py-4 rounded-2xl font-black text-xl shadow-lg shadow-rose-900/20 transition-all"
              disabled={gameState.player_order.length < 5}
              onClick={() => start(gameState?.room_id || room)}>
              START ADVENTURE
              {gameState.player_order.length < 5 && (
                <span className="block text-xs font-normal text-slate-500 mt-1">
                  Need {5 - gameState.player_order.length} more player{5 - gameState.player_order.length !== 1 ? 's' : ''}
                </span>
              )}
            </button>
          ) : (
            <div className="mt-8 w-full bg-slate-800 py-4 rounded-2xl text-center text-slate-500 font-bold">
              Waiting for host to start...
            </div>
          )}
        </div>
      )}

      {/* 2. PROPOSING */}
      {gameState?.phase === "PROPOSING" && (
        <div className="bg-slate-900 p-6 rounded-2xl border border-slate-800 shadow-xl">
          <h3 className="text-center text-slate-500 text-[10px] tracking-[0.4em] uppercase mb-4 font-black">Proposing Team</h3>
          <p className="text-center text-yellow-400 mb-6 font-bold text-sm bg-yellow-400/5 py-3 rounded-xl border border-yellow-400/10">
            Leader must select <span className="text-xl px-1 underline">{gameState.required_players}</span> heroes
          </p>
          <div className="space-y-2">
            {gameState.player_order.map(id => {
              const p = gameState.players[id];
              const isMeLeader = gameState.players[name]?.is_leader;
              return (
                <div key={id} className={`p-4 rounded-xl border flex justify-between items-center transition-all
                  ${p.is_leader ? 'border-yellow-500 bg-yellow-500/10' : 'border-slate-800 bg-slate-950/30'}
                  ${!p.is_connected ? 'opacity-40' : ''}`}>
                  <div className="flex items-center gap-4">
                    {isMeLeader && (
                      <input type="checkbox" className="w-6 h-6 accent-blue-500 cursor-pointer"
                        onChange={(e) => handleSelectPlayer(id, e.target.checked)}
                        checked={selectedTeam.includes(id)}
                        disabled={!selectedTeam.includes(id) && selectedTeam.length >= (gameState?.required_players ?? 0)} />
                    )}
                    <div className="flex items-center gap-2">
                      <div className={`w-2 h-2 rounded-full ${p.is_connected ? 'bg-emerald-500' : 'bg-slate-600'}`} />
                      <span className={`font-bold text-lg ${selectedTeam.includes(id) ? 'text-blue-400' : ''}`}>{p.name}</span>
                    </div>
                  </div>
                  <div className="flex gap-2 items-center">
                    {!p.is_connected && <span className="text-[8px] bg-slate-700 px-2 py-0.5 rounded-full text-slate-400 font-black">OFFLINE</span>}
                    {p.is_leader && <span className="bg-yellow-500 text-black text-[10px] px-2 py-0.5 rounded-full font-black">LEADER</span>}
                  </div>
                </div>
              );
            })}
          </div>
          {gameState.players[name]?.is_leader && (
            <button
              className="w-full bg-emerald-600 hover:bg-emerald-500 disabled:bg-slate-700 py-4 rounded-2xl font-black text-lg mt-8 transition-all"
              disabled={selectedTeam.length !== gameState.required_players}
              onClick={() => proposeTeam(selectedTeam)}>
              FINALIZE TEAM
            </button>
          )}
        </div>
      )}

      {/* 3. VOTING */}
      {gameState?.phase === "VOTING" && (
        <div className="bg-slate-900 p-8 rounded-3xl border-2 border-yellow-500/20 shadow-2xl">
          <h3 className="text-center text-slate-500 text-[10px] tracking-widest uppercase mb-4">Approve this Expedition?</h3>
          <div className="flex flex-wrap justify-center gap-2 mb-8">
            {gameState.current_team.map(id => (
              <span key={id} className="bg-blue-500/10 text-blue-400 border border-blue-500/20 px-4 py-2 rounded-xl font-black text-sm uppercase">
                {gameState.players[id]?.name}
              </span>
            ))}
          </div>

          {hasVoted ? (
            <div className="text-center py-4">
              <p className="text-slate-400 font-bold animate-pulse">Vote submitted — waiting for others...</p>
            </div>
          ) : (
            <div className="grid grid-cols-2 gap-4 mb-8">
              <button className="bg-emerald-600 hover:bg-emerald-500 py-5 rounded-2xl font-black text-xl shadow-lg shadow-emerald-900/20" onClick={() => sendVote(true)}>APPROVE</button>
              <button className="bg-rose-600 hover:bg-rose-500 py-5 rounded-2xl font-black text-xl shadow-lg shadow-rose-900/20" onClick={() => sendVote(false)}>REJECT</button>
            </div>
          )}

          <div className="border-t border-slate-800 pt-6">
            <p className="text-center text-[10px] text-slate-600 uppercase tracking-widest mb-3">Waiting for votes</p>
            <div className="flex justify-center gap-3">
              {gameState.player_order.map(id => (
                <div key={id} title={gameState.players[id]?.name}
                  className={`w-3 h-3 rounded-full transition-all ${gameState.votes && gameState.votes[id] !== undefined ? 'bg-blue-500' : 'bg-slate-800'}`} />
              ))}
            </div>
          </div>
        </div>
      )}

      {/* 4. MISSION */}
      {gameState?.phase === "MISSION" && (
        <div className="bg-slate-900 p-8 rounded-3xl border-2 border-blue-500/30 shadow-2xl">
          <h3 className="text-center text-blue-400 text-[10px] tracking-[0.4em] uppercase mb-6 font-black">Mission Execution</h3>
          {gameState.current_team.includes(name) ? (
            missionVoted !== null ? (
              <div className="text-center py-8 space-y-4">
                <div className={`text-5xl font-black ${missionVoted ? 'text-emerald-400' : 'text-rose-400'}`}>
                  {missionVoted ? '⚔️ SUCCESS' : '💀 FAIL'}
                </div>
                <p className="text-slate-400 font-medium">
                  คุณโหวต <span className={`font-black ${missionVoted ? 'text-emerald-400' : 'text-rose-400'}`}>
                    {missionVoted ? 'SUCCESS' : 'FAIL'}
                  </span>
                </p>
                <p className="text-slate-600 text-sm animate-pulse">รอผู้เล่นคนอื่นโหวต...</p>
              </div>
            ) : (
              <div className="grid grid-cols-1 gap-4 text-white">
                <button className="bg-emerald-600 hover:bg-emerald-500 py-8 rounded-3xl font-black text-3xl shadow-xl shadow-emerald-900/30"
                  onClick={() => sendMissionVote(true)}>SUCCESS</button>
                <button
                  className={`py-8 rounded-3xl font-black text-3xl shadow-xl transition-all
                    ${myRole?.alignment === 'Good' ? 'bg-slate-800 text-slate-600 opacity-50 cursor-not-allowed' : 'bg-rose-600 hover:bg-rose-500 shadow-rose-900/30'}`}
                  disabled={myRole?.alignment === 'Good'}
                  onClick={() => sendMissionVote(false)}>FAIL</button>
              </div>
            )
          ) : (
            <div className="text-center py-10 space-y-4">
              <div className="w-12 h-12 border-4 border-blue-500 border-t-transparent rounded-full animate-spin mx-auto"></div>
              <p className="text-slate-400 font-medium animate-pulse">Quest in progress...</p>
            </div>
          )}
        </div>
      )}

      {/* 5. MISSION RESULT */}
      {gameState?.phase === "MISSION_RESULT" && (() => {
        const latest = gameState.mission_history?.[gameState.mission_history.length - 1];
        const success = latest?.success ?? false;
        return (
          <div className={`p-8 rounded-3xl border-2 shadow-2xl text-center space-y-6
            ${success ? 'bg-blue-500/5 border-blue-500/30' : 'bg-rose-500/5 border-rose-500/30'}`}>
            <p className="text-[10px] tracking-[0.4em] uppercase font-black text-slate-500">Mission {latest?.round} Result</p>
            <div className={`text-7xl font-black ${success ? 'text-blue-400' : 'text-rose-400'}`}>
              {success ? '⚔️' : '💀'}
            </div>
            <h2 className={`text-4xl font-black ${success ? 'text-blue-400' : 'text-rose-400'}`}>
              {success ? 'Mission Success!' : 'Mission Failed!'}
            </h2>
            {!success && (
              <p className="text-slate-400 text-sm">
                <span className="text-rose-400 font-black">{latest?.fail_count}</span> fail vote{latest?.fail_count !== 1 ? 's' : ''} cast in secret
              </p>
            )}
            <div className="flex justify-center gap-3 pt-2">
              {gameState.mission_history.map((m) => (
                <div key={m.round} className={`w-10 h-10 rounded-full flex items-center justify-center font-black text-sm border-2
                  ${m.success ? 'bg-blue-600 border-blue-400 text-white' : 'bg-rose-600 border-rose-400 text-white'}`}>
                  {m.success ? '✓' : '✗'}
                </div>
              ))}
            </div>
            <button
              className={`w-full py-4 rounded-2xl font-black text-lg transition-all shadow-lg
                ${success ? 'bg-blue-600 hover:bg-blue-500 shadow-blue-900/30' : 'bg-rose-600 hover:bg-rose-500 shadow-rose-900/30'}`}
              onClick={sendNextRound}>
              NEXT ROUND →
            </button>
          </div>
        );
      })()}

      {/* 6. ASSASSINATION */}
      {gameState?.phase === "ASSASSINATION" && (
        <div className="bg-slate-900 p-8 rounded-3xl border-2 border-rose-500/40 shadow-2xl">
          <h3 className="text-center text-rose-400 text-[10px] tracking-[0.4em] uppercase mb-2 font-black">Assassination</h3>
          <p className="text-center text-slate-400 text-sm mb-8">
            Good has won 3 missions — but the <span className="text-rose-400 font-black">Assassin</span> may still strike...
          </p>
          {gameState.assassin_id === name ? (
            <div className="space-y-3">
              <p className="text-center text-yellow-400 font-bold mb-4">
                Choose who you think is <span className="text-emerald-400">Merlin</span>
              </p>
              {gameState.player_order.filter(id => id !== name).map(id => {
                const p = gameState.players[id];
                return (
                  <button key={id}
                    className="w-full p-4 rounded-xl border border-slate-700 bg-slate-800/50 hover:border-rose-500 hover:bg-rose-500/10 flex items-center gap-3 transition-all"
                    onClick={() => sendAssassinate(id)}>
                    <div className={`w-2 h-2 rounded-full ${p.is_connected ? 'bg-emerald-500' : 'bg-slate-600'}`} />
                    <span className="font-bold text-lg">{p.name}</span>
                  </button>
                );
              })}
            </div>
          ) : (
            <div className="text-center py-10 space-y-4">
              <div className="text-5xl animate-pulse">🗡️</div>
              <p className="text-slate-400 font-medium animate-pulse">The Assassin is choosing their target...</p>
            </div>
          )}
        </div>
      )}

      {/* 7. END */}
      {gameState?.phase === "END" && (
        <div className={`p-8 rounded-3xl border-2 shadow-2xl text-center space-y-6
          ${gameState.winner_side === 'Good' ? 'bg-blue-500/5 border-blue-500/30' : 'bg-rose-500/5 border-rose-500/30'}`}>
          <div className="text-6xl">{gameState.winner_side === 'Good' ? '🏆' : '💀'}</div>
          <h2 className={`text-4xl font-black ${gameState.winner_side === 'Good' ? 'text-blue-400' : 'text-rose-400'}`}>
            {gameState.winner_side === 'Good' ? 'Good Wins!' : 'Evil Wins!'}
          </h2>
          <p className="text-slate-400 text-sm">
            {gameState.winner_side === 'Good' ? 'The forces of Arthur have prevailed!' : 'Darkness has fallen over Avalon...'}
          </p>

          {/* Mission Summary */}
          <div className="flex justify-center gap-2">
            {gameState.mission_history?.map((m) => (
              <div key={m.round} className={`w-10 h-10 rounded-full flex items-center justify-center font-black text-sm border-2
                ${m.success ? 'bg-blue-600 border-blue-400 text-white' : 'bg-rose-600 border-rose-400 text-white'}`}>
                {m.success ? '✓' : '✗'}
              </div>
            ))}
          </div>

          {/* Revealed Roles */}
          {revealedRoles.length > 0 && (
            <div className="border-t border-slate-800 pt-6 text-left">
              <p className="text-[10px] tracking-[0.4em] uppercase font-black text-slate-500 text-center mb-4">Roles Revealed</p>
              <div className="space-y-2">
                {revealedRoles.map(p => (
                  <div key={p.id} className={`flex justify-between items-center px-4 py-3 rounded-xl border
                    ${p.alignment === 'Good' ? 'bg-blue-500/5 border-blue-500/20' : 'bg-rose-500/5 border-rose-500/20'}`}>
                    <div className="flex items-center gap-3">
                      <span className={`w-2 h-2 rounded-full ${p.alignment === 'Good' ? 'bg-blue-400' : 'bg-rose-400'}`} />
                      <span className="font-bold">{p.name}</span>
                      {p.name === name && <span className="text-[8px] bg-slate-700 px-2 py-0.5 rounded-full text-slate-400 font-black">YOU</span>}
                    </div>
                    <div className="flex items-center gap-2">
                      <span className={`text-[10px] px-2 py-0.5 rounded-full font-black
                        ${p.alignment === 'Good' ? 'bg-blue-500/10 text-blue-400' : 'bg-rose-500/10 text-rose-400'}`}>
                        {p.role}
                      </span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}

      {/* ROLE CARD */}
      {myRole && (
        <div className="mt-8 p-6 bg-slate-900 border border-slate-800 rounded-3xl shadow-2xl overflow-hidden relative">
          <div className={`absolute top-0 left-0 w-1 h-full ${myRole.alignment === 'Good' ? 'bg-emerald-500' : 'bg-rose-500'}`} />
          <p className="text-[10px] tracking-[0.5em] text-slate-500 uppercase mb-2 font-black">Secret Identity</p>
          <div className="flex justify-between items-start mb-3">
            <h1 className="text-4xl font-black text-white italic tracking-tighter">{myRole.role}</h1>
            <span className={`text-[10px] px-3 py-1 rounded-full font-black uppercase tracking-widest
              ${myRole.alignment === "Good" ? "bg-emerald-500/10 text-emerald-500" : "bg-rose-500/10 text-rose-500"}`}>
              {myRole.alignment}
            </span>
          </div>
          <p className="text-slate-500 text-xs leading-relaxed mb-4">{myRole.role_desc}</p>
          {myRole.known_players?.length > 0 && (
            <div className="border-t border-slate-800 pt-4">
              <p className="text-[10px] tracking-widest text-slate-500 uppercase font-black mb-2">You know...</p>
              <div className="space-y-2">
                {myRole.known_players.map(p => (
                  <div key={p.id} className="flex justify-between items-center bg-slate-800/50 px-3 py-2 rounded-lg">
                    <span className="font-bold text-sm">{p.name}</span>
                    <span className={`text-[10px] px-2 py-0.5 rounded-full font-black
                      ${['Evil', 'Assassin', 'Morgana', 'Mordred', 'Minion', 'Oberon'].includes(p.shown_role)
                        ? 'bg-rose-500/10 text-rose-400'
                        : 'bg-yellow-500/10 text-yellow-400'}`}>
                      {p.shown_role}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </div>
  );
}

export default App;