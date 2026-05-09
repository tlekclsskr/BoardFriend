export interface Player {
    id: string;
    name: string;
    is_leader: boolean;
    is_connected: boolean;
}

export interface MissionResult {
    round: number;
    success: boolean;
    fail_count: number;
}

export interface GameState {
    room_id: string;
    players: { [key: string]: Player };
    player_order: string[];
    phase: "LOBBY" | "PROPOSING" | "VOTING" | "MISSION" | "MISSION_RESULT" | "ASSASSINATION" | "END";
    current_round: number;
    current_team: string[];
    vote_track: number;
    votes: { [key: string]: boolean };
    required_players: number;
    evil_score: number;
    good_score: number;
    mission_history: MissionResult[];
    assassin_id: string;
    winner_side: string;
}

export interface KnownPlayer {
    id: string;
    name: string;
    shown_role: string;
}

export interface RevealedPlayer {
    id: string;
    name: string;
    role: string;
    alignment: string;
}

export interface MyRole {
    role: string;
    role_desc: string;
    alignment: string;
    known_players: KnownPlayer[];
}