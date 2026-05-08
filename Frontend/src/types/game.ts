export interface Player {
    id: string;
    name: string;
    is_leader: boolean;
    is_connected: boolean;
}

export interface GameState {
    room_id: string;
    players: { [key: string]: Player };
    player_order: string[];
    phase: "LOBBY" | "PROPOSING" | "VOTING" | "MISSION" | "ASSASSINATION" | "END";
    current_round: number;
    current_team: string[];
    vote_track: number;
    votes: { [key: string]: boolean };
    required_players: number;
    evil_score: number;
    good_score: number;
}

export interface MyRole {
    role: string;
    alignment: string;
}