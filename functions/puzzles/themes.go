package puzzles

// Theme es un tema táctico con su nombre y explicación en español.
type Theme struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Selectable son los temas que se pueden elegir para practicar, en orden.
var Selectable = []string{
	"mateIn1", "mateIn2", "mateIn3", "fork", "pin", "skewer", "discoveredAttack",
	"hangingPiece", "backRankMate", "sacrifice", "deflection", "attraction",
	"trappedPiece", "doubleCheck", "capturingDefender", "intermezzo", "quietMove",
	"smotheredMate", "promotion", "zugzwang", "opening", "endgame",
}

var themes = map[string]Theme{
	"mateIn1":           {Name: "Mate en 1", Description: "Da jaque mate en una jugada."},
	"mateIn2":           {Name: "Mate en 2", Description: "Fuerza el jaque mate en dos jugadas."},
	"mateIn3":           {Name: "Mate en 3", Description: "Fuerza el jaque mate en tres jugadas."},
	"mateIn4":           {Name: "Mate en 4", Description: "Fuerza el jaque mate en cuatro jugadas."},
	"mateIn5":           {Name: "Mate en 5 o más", Description: "Una larga secuencia que acaba en mate."},
	"mate":              {Name: "Mate", Description: "Gana la partida con jaque mate."},
	"fork":              {Name: "Horquilla", Description: "Una pieza ataca a dos o más piezas a la vez y el rival no puede salvarlas todas."},
	"pin":               {Name: "Clavada", Description: "Una pieza no puede moverse porque dejaría expuesta otra más valiosa detrás (o al rey)."},
	"skewer":            {Name: "Ensartada", Description: "Se ataca una pieza valiosa; al apartarse, queda expuesta la que estaba detrás."},
	"discoveredAttack":  {Name: "Ataque a la descubierta", Description: "Al mover una pieza se destapa el ataque de otra que estaba detrás."},
	"discoveredCheck":   {Name: "Jaque a la descubierta", Description: "Al mover una pieza se destapa un jaque de otra."},
	"doubleCheck":       {Name: "Jaque doble", Description: "Dos piezas dan jaque a la vez: el rey está obligado a moverse."},
	"hangingPiece":      {Name: "Pieza colgada", Description: "Una pieza del rival está sin defender: cógela."},
	"backRankMate":      {Name: "Mate del pasillo", Description: "El rey está encerrado por sus propios peones en la última fila."},
	"smotheredMate":     {Name: "Mate de la coz", Description: "Un caballo da mate a un rey rodeado (ahogado) por sus propias piezas."},
	"sacrifice":         {Name: "Sacrificio", Description: "Se entrega material a cambio de algo mejor: mate, más material o ataque."},
	"deflection":        {Name: "Desviación", Description: "Se obliga a una pieza defensora a abandonar su tarea."},
	"attraction":        {Name: "Atracción", Description: "Se atrae una pieza del rival (a menudo el rey) a una casilla donde queda expuesta."},
	"capturingDefender": {Name: "Eliminar al defensor", Description: "Se captura la pieza que defendía a otra, que queda desprotegida."},
	"trappedPiece":      {Name: "Pieza atrapada", Description: "Una pieza del rival no tiene casillas seguras y se puede ganar."},
	"intermezzo":        {Name: "Jugada intermedia", Description: "Antes de la jugada esperada se intercala otra más fuerte (a menudo un jaque)."},
	"quietMove":         {Name: "Jugada tranquila", Description: "La clave no es un jaque ni una captura, sino una jugada silenciosa que prepara una amenaza imparable."},
	"promotion":         {Name: "Coronación", Description: "Un peón llega a la última fila y se convierte en otra pieza."},
	"underPromotion":    {Name: "Subpromoción", Description: "Se corona en una pieza distinta de la dama."},
	"advancedPawn":      {Name: "Peón avanzado", Description: "Un peón cerca de coronar decide la partida."},
	"zugzwang":          {Name: "Zugzwang", Description: "El rival está obligado a mover y cualquier jugada empeora su posición."},
	"clearance":         {Name: "Despeje", Description: "Se libera una casilla, fila o diagonal para otra pieza."},
	"interference":      {Name: "Interferencia", Description: "Se coloca una pieza entre dos piezas rivales para cortar su conexión."},
	"xRayAttack":        {Name: "Rayos X", Description: "Una pieza ataca o defiende a través de otra."},
	"exposedKing":       {Name: "Rey expuesto", Description: "El rey rival tiene poca protección y se puede atacar."},
	"kingsideAttack":    {Name: "Ataque en el flanco de rey", Description: "Ataque contra el rey enrocado corto."},
	"queensideAttack":   {Name: "Ataque en el flanco de dama", Description: "Ataque contra el rey enrocado largo."},
	"attackingF2F7":     {Name: "Ataque a f2/f7", Description: "Se ataca el punto débil junto al rey sin enrocar."},
	"defensiveMove":     {Name: "Jugada defensiva", Description: "La solución es defenderse con precisión para no perder material."},
	"enPassant":         {Name: "Captura al paso", Description: "La solución usa la captura al paso."},
	"castling":          {Name: "Enroque", Description: "La solución incluye enrocar."},
	"crushing":          {Name: "Ventaja decisiva", Description: "La solución deja una ventaja que decide la partida."},
	"advantage":         {Name: "Ventaja", Description: "La solución deja una ventaja clara."},
	"equality":          {Name: "Igualar", Description: "Desde una posición peor, la solución consigue igualar."},
	"opening":           {Name: "Apertura", Description: "Táctica en los primeros movimientos de la partida."},
	"middlegame":        {Name: "Medio juego", Description: "Táctica en el medio juego."},
	"endgame":           {Name: "Final", Description: "Táctica con pocas piezas en el tablero."},
	"rookEndgame":       {Name: "Final de torres", Description: "Final con torres y peones."},
	"pawnEndgame":       {Name: "Final de peones", Description: "Final con solo reyes y peones."},
	"knightEndgame":     {Name: "Final de caballos", Description: "Final con caballos y peones."},
	"bishopEndgame":     {Name: "Final de alfiles", Description: "Final con alfiles y peones."},
	"queenEndgame":      {Name: "Final de damas", Description: "Final con damas y peones."},
	"queenRookEndgame":  {Name: "Final de dama y torre", Description: "Final con damas y torres."},
	"oneMove":           {Name: "Una jugada", Description: "La solución es una sola jugada."},
	"short":             {Name: "Corto", Description: "Solución de dos jugadas."},
	"long":              {Name: "Largo", Description: "Solución de tres jugadas."},
	"veryLong":          {Name: "Muy largo", Description: "Solución de cuatro o más jugadas."},
}

// Info devuelve el tema traducido. Los temas desconocidos (nombres de mates
// clásicos, "master"...) devuelven ok=false.
func Info(key string) (Theme, bool) {
	t, ok := themes[key]
	t.Key = key
	return t, ok
}

// SelectableThemes devuelve los temas para el selector de la app.
func SelectableThemes() []Theme {
	out := make([]Theme, 0, len(Selectable))
	for _, k := range Selectable {
		t, _ := Info(k)
		out = append(out, t)
	}
	return out
}

// Ignorados al mostrar los temas de un puzzle: no enseñan nada.
var hiddenThemes = map[string]bool{
	"oneMove": true, "short": true, "long": true, "veryLong": true,
	"crushing": true, "advantage": true, "middlegame": true, "mate": true,
}

// Describe devuelve los temas de un puzzle que vale la pena enseñar.
func Describe(keys []string) []Theme {
	out := []Theme{} // nunca nil: en JSON tiene que ser [] y no null
	for _, k := range keys {
		if hiddenThemes[k] {
			continue
		}
		if t, ok := Info(k); ok {
			out = append(out, t)
		}
	}
	return out
}
