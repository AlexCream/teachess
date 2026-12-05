export namespace analisis {
	
	export class Eval {
	    cp: number;
	    mate: number;
	    isMate: boolean;
	    text: string;
	
	    static createFrom(source: any = {}) {
	        return new Eval(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cp = source["cp"];
	        this.mate = source["mate"];
	        this.isMate = source["isMate"];
	        this.text = source["text"];
	    }
	}
	export class Summary {
	    accuracy: number;
	    counts: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new Summary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.accuracy = source["accuracy"];
	        this.counts = source["counts"];
	    }
	}
	export class Move {
	    ply: number;
	    color: string;
	    san: string;
	    uci: string;
	    fenBefore: string;
	    fenAfter: string;
	    evalBefore: Eval;
	    evalAfter: Eval;
	    bestUci: string;
	    bestSan: string;
	    bestLine: string[];
	    winLoss: number;
	    accuracy: number;
	    class: string;
	    explanation: string[];
	
	    static createFrom(source: any = {}) {
	        return new Move(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ply = source["ply"];
	        this.color = source["color"];
	        this.san = source["san"];
	        this.uci = source["uci"];
	        this.fenBefore = source["fenBefore"];
	        this.fenAfter = source["fenAfter"];
	        this.evalBefore = this.convertValues(source["evalBefore"], Eval);
	        this.evalAfter = this.convertValues(source["evalAfter"], Eval);
	        this.bestUci = source["bestUci"];
	        this.bestSan = source["bestSan"];
	        this.bestLine = source["bestLine"];
	        this.winLoss = source["winLoss"];
	        this.accuracy = source["accuracy"];
	        this.class = source["class"];
	        this.explanation = source["explanation"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Game {
	    version: number;
	    moves: Move[];
	    evals: Eval[];
	    white: Summary;
	    black: Summary;
	
	    static createFrom(source: any = {}) {
	        return new Game(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.moves = this.convertValues(source["moves"], Move);
	        this.evals = this.convertValues(source["evals"], Eval);
	        this.white = this.convertValues(source["white"], Summary);
	        this.black = this.convertValues(source["black"], Summary);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace bot {
	
	export class Level {
	    number: number;
	    name: string;
	    approxElo: string;
	
	    static createFrom(source: any = {}) {
	        return new Level(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.number = source["number"];
	        this.name = source["name"];
	        this.approxElo = source["approxElo"];
	    }
	}

}

export namespace gameplay {
	
	export class ReplayMove {
	    san: string;
	    uci: string;
	    color: string;
	    fen: string;
	    check: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ReplayMove(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.san = source["san"];
	        this.uci = source["uci"];
	        this.color = source["color"];
	        this.fen = source["fen"];
	        this.check = source["check"];
	    }
	}
	export class State {
	    fen: string;
	    turn: string;
	    playerColor: string;
	    legalMoves: string[];
	    lastMove: string;
	    history: string[];
	    inCheck: boolean;
	    over: boolean;
	    result: string;
	    winner: string;
	    reason: string;
	    level: number;
	    pgn: string;
	    savedId: number;
	    hints: number;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fen = source["fen"];
	        this.turn = source["turn"];
	        this.playerColor = source["playerColor"];
	        this.legalMoves = source["legalMoves"];
	        this.lastMove = source["lastMove"];
	        this.history = source["history"];
	        this.inCheck = source["inCheck"];
	        this.over = source["over"];
	        this.result = source["result"];
	        this.winner = source["winner"];
	        this.reason = source["reason"];
	        this.level = source["level"];
	        this.pgn = source["pgn"];
	        this.savedId = source["savedId"];
	        this.hints = source["hints"];
	    }
	}

}

export namespace main {
	
	export class GameView {
	    id: number;
	    name: string;
	    playerName: string;
	    playerColor: string;
	    level: number;
	    result: string;
	    reason: string;
	    plyCount: number;
	    analyzed: boolean;
	    createdAt: string;
	    pgn: string;
	    startFen: string;
	    moves: gameplay.ReplayMove[];
	    analysis?: analisis.Game;
	
	    static createFrom(source: any = {}) {
	        return new GameView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.playerName = source["playerName"];
	        this.playerColor = source["playerColor"];
	        this.level = source["level"];
	        this.result = source["result"];
	        this.reason = source["reason"];
	        this.plyCount = source["plyCount"];
	        this.analyzed = source["analyzed"];
	        this.createdAt = source["createdAt"];
	        this.pgn = source["pgn"];
	        this.startFen = source["startFen"];
	        this.moves = this.convertValues(source["moves"], gameplay.ReplayMove);
	        this.analysis = this.convertValues(source["analysis"], analisis.Game);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Insight {
	    fen: string;
	    eval: analisis.Eval;
	    bestUci: string;
	    bestSan: string;
	
	    static createFrom(source: any = {}) {
	        return new Insight(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fen = source["fen"];
	        this.eval = this.convertValues(source["eval"], analisis.Eval);
	        this.bestUci = source["bestUci"];
	        this.bestSan = source["bestSan"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace storage {
	
	export class GameSummary {
	    id: number;
	    name: string;
	    playerName: string;
	    playerColor: string;
	    level: number;
	    result: string;
	    reason: string;
	    plyCount: number;
	    analyzed: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new GameSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.playerName = source["playerName"];
	        this.playerColor = source["playerColor"];
	        this.level = source["level"];
	        this.result = source["result"];
	        this.reason = source["reason"];
	        this.plyCount = source["plyCount"];
	        this.analyzed = source["analyzed"];
	        this.createdAt = source["createdAt"];
	    }
	}

}

