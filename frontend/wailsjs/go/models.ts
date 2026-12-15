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
	
	export class Options {
	    mode: string;
	    color: string;
	    level: number;
	    fen: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new Options(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.color = source["color"];
	        this.level = source["level"];
	        this.fen = source["fen"];
	        this.name = source["name"];
	    }
	}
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
	    mode: string;
	    startFen: string;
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
	    opening?: openings.Opening;
	
	    static createFrom(source: any = {}) {
	        return new State(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fen = source["fen"];
	        this.turn = source["turn"];
	        this.playerColor = source["playerColor"];
	        this.mode = source["mode"];
	        this.startFen = source["startFen"];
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
	        this.opening = this.convertValues(source["opening"], openings.Opening);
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

export namespace lessons {
	
	export class Board {
	    fen: string;
	    turn: string;
	    legalMoves: string[];
	    inCheck: boolean;
	    checkmate: boolean;
	    stalemate: boolean;
	    lastMove: string;
	    san: string;
	
	    static createFrom(source: any = {}) {
	        return new Board(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fen = source["fen"];
	        this.turn = source["turn"];
	        this.legalMoves = source["legalMoves"];
	        this.inCheck = source["inCheck"];
	        this.checkmate = source["checkmate"];
	        this.stalemate = source["stalemate"];
	        this.lastMove = source["lastMove"];
	        this.san = source["san"];
	    }
	}
	export class Task {
	    kind?: string;
	    prompt: string;
	    moves?: string[];
	    goal?: string;
	    hint: string;
	    success: string;
	    squares?: string[];
	    options?: string[];
	    answer: number;
	
	    static createFrom(source: any = {}) {
	        return new Task(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.kind = source["kind"];
	        this.prompt = source["prompt"];
	        this.moves = source["moves"];
	        this.goal = source["goal"];
	        this.hint = source["hint"];
	        this.success = source["success"];
	        this.squares = source["squares"];
	        this.options = source["options"];
	        this.answer = source["answer"];
	    }
	}
	export class Step {
	    title: string;
	    text: string[];
	    fen: string;
	    arrows?: string[][];
	    highlights?: string[];
	    task?: Task;
	
	    static createFrom(source: any = {}) {
	        return new Step(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.text = source["text"];
	        this.fen = source["fen"];
	        this.arrows = source["arrows"];
	        this.highlights = source["highlights"];
	        this.task = this.convertValues(source["task"], Task);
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
	export class Lesson {
	    id: string;
	    group: string;
	    title: string;
	    summary: string;
	    keyPoints: string[];
	    steps: Step[];
	
	    static createFrom(source: any = {}) {
	        return new Lesson(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.group = source["group"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.keyPoints = source["keyPoints"];
	        this.steps = this.convertValues(source["steps"], Step);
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

export namespace main {
	
	export class GameView {
	    id: number;
	    name: string;
	    playerName: string;
	    playerColor: string;
	    kind: string;
	    level: number;
	    result: string;
	    reason: string;
	    plyCount: number;
	    analyzed: boolean;
	    createdAt: string;
	    finalFen: string;
	    pgn: string;
	    startFen: string;
	    moves: gameplay.ReplayMove[];
	    analysis?: analisis.Game;
	    opening?: openings.Opening;
	
	    static createFrom(source: any = {}) {
	        return new GameView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.playerName = source["playerName"];
	        this.playerColor = source["playerColor"];
	        this.kind = source["kind"];
	        this.level = source["level"];
	        this.result = source["result"];
	        this.reason = source["reason"];
	        this.plyCount = source["plyCount"];
	        this.analyzed = source["analyzed"];
	        this.createdAt = source["createdAt"];
	        this.finalFen = source["finalFen"];
	        this.pgn = source["pgn"];
	        this.startFen = source["startFen"];
	        this.moves = this.convertValues(source["moves"], gameplay.ReplayMove);
	        this.analysis = this.convertValues(source["analysis"], analisis.Game);
	        this.opening = this.convertValues(source["opening"], openings.Opening);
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
	export class ImportResult {
	    imported: number;
	    firstId: number;
	    errors: string[];
	    canceled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ImportResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.imported = source["imported"];
	        this.firstId = source["firstId"];
	        this.errors = source["errors"];
	        this.canceled = source["canceled"];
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
	export class PositionCheck {
	    fen: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new PositionCheck(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.fen = source["fen"];
	        this.error = source["error"];
	    }
	}
	export class ProfileStats {
	    games: storage.GameStats;
	    puzzles: storage.PuzzleStats;
	    activeDays: string[];
	
	    static createFrom(source: any = {}) {
	        return new ProfileStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.games = this.convertValues(source["games"], storage.GameStats);
	        this.puzzles = this.convertValues(source["puzzles"], storage.PuzzleStats);
	        this.activeDays = source["activeDays"];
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
	export class PuzzleCard {
	    id: string;
	    rating: number;
	    fen: string;
	    playerColor: string;
	    themes: puzzles.Theme[];
	    status: string;
	    best: string;
	    attempts: number;
	    lastAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PuzzleCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.rating = source["rating"];
	        this.fen = source["fen"];
	        this.playerColor = source["playerColor"];
	        this.themes = this.convertValues(source["themes"], puzzles.Theme);
	        this.status = source["status"];
	        this.best = source["best"];
	        this.attempts = source["attempts"];
	        this.lastAt = source["lastAt"];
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
	export class PuzzleFilter {
	    theme: string;
	    status: string;
	    sort: string;
	    minRating: number;
	    maxRating: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new PuzzleFilter(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.status = source["status"];
	        this.sort = source["sort"];
	        this.minRating = source["minRating"];
	        this.maxRating = source["maxRating"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class PuzzlePage {
	    items: PuzzleCard[];
	    total: number;
	    page: number;
	    pages: number;
	    counts: Record<string, number>;
	
	    static createFrom(source: any = {}) {
	        return new PuzzlePage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], PuzzleCard);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pages = source["pages"];
	        this.counts = source["counts"];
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
	export class PuzzleView {
	    id: string;
	    rating: number;
	    setupFen: string;
	    setupMove: string;
	    fen: string;
	    turn: string;
	    playerColor: string;
	    legalMoves: string[];
	    lastMove: string;
	    inCheck: boolean;
	    history: string[];
	    done: boolean;
	    failed: boolean;
	    mistakes: number;
	    hints: number;
	    replay: boolean;
	    themes: puzzles.Theme[];
	    solution: string[];
	    result: string;
	    wrongSan: string;
	    wrongFen: string;
	    user: storage.PuzzleStats;
	    ratingDelta: number;
	    rated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PuzzleView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.rating = source["rating"];
	        this.setupFen = source["setupFen"];
	        this.setupMove = source["setupMove"];
	        this.fen = source["fen"];
	        this.turn = source["turn"];
	        this.playerColor = source["playerColor"];
	        this.legalMoves = source["legalMoves"];
	        this.lastMove = source["lastMove"];
	        this.inCheck = source["inCheck"];
	        this.history = source["history"];
	        this.done = source["done"];
	        this.failed = source["failed"];
	        this.mistakes = source["mistakes"];
	        this.hints = source["hints"];
	        this.replay = source["replay"];
	        this.themes = this.convertValues(source["themes"], puzzles.Theme);
	        this.solution = source["solution"];
	        this.result = source["result"];
	        this.wrongSan = source["wrongSan"];
	        this.wrongFen = source["wrongFen"];
	        this.user = this.convertValues(source["user"], storage.PuzzleStats);
	        this.ratingDelta = source["ratingDelta"];
	        this.rated = source["rated"];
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

export namespace openings {
	
	export class Opening {
	    eco: string;
	    name: string;
	    nameEn: string;
	    ply: number;
	
	    static createFrom(source: any = {}) {
	        return new Opening(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.eco = source["eco"];
	        this.name = source["name"];
	        this.nameEn = source["nameEn"];
	        this.ply = source["ply"];
	    }
	}

}

export namespace puzzles {
	
	export class Theme {
	    key: string;
	    name: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new Theme(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.description = source["description"];
	    }
	}

}

export namespace storage {
	
	export class Board {
	    id: number;
	    name: string;
	    fen: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Board(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.fen = source["fen"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class GameStats {
	    botGames: number;
	    wins: number;
	    draws: number;
	    losses: number;
	    bestLevel: number;
	    human: number;
	    imported: number;
	
	    static createFrom(source: any = {}) {
	        return new GameStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.botGames = source["botGames"];
	        this.wins = source["wins"];
	        this.draws = source["draws"];
	        this.losses = source["losses"];
	        this.bestLevel = source["bestLevel"];
	        this.human = source["human"];
	        this.imported = source["imported"];
	    }
	}
	export class GameSummary {
	    id: number;
	    name: string;
	    playerName: string;
	    playerColor: string;
	    kind: string;
	    level: number;
	    result: string;
	    reason: string;
	    plyCount: number;
	    analyzed: boolean;
	    createdAt: string;
	    finalFen: string;
	
	    static createFrom(source: any = {}) {
	        return new GameSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.playerName = source["playerName"];
	        this.playerColor = source["playerColor"];
	        this.kind = source["kind"];
	        this.level = source["level"];
	        this.result = source["result"];
	        this.reason = source["reason"];
	        this.plyCount = source["plyCount"];
	        this.analyzed = source["analyzed"];
	        this.createdAt = source["createdAt"];
	        this.finalFen = source["finalFen"];
	    }
	}
	export class PuzzleStats {
	    rating: number;
	    played: number;
	    solved: number;
	    streak: number;
	
	    static createFrom(source: any = {}) {
	        return new PuzzleStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rating = source["rating"];
	        this.played = source["played"];
	        this.solved = source["solved"];
	        this.streak = source["streak"];
	    }
	}

}

