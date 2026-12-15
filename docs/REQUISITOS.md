# Teachess — Plan

App de escritorio para aprender ajedrez: jugar contra Stockfish y tener un "maestro" que explique.

## Qué quiero que haga

**Jugar**
- Tablero interactivo contra Stockfish
- Elegir color y nivel de dificultad
- Coronación con selector, deshacer jugada
- Más adelante: reloj, empezar desde una posición

**Maestro**
- Pistas (mostrar mejor jugada)
- Barra de evaluación (que se pueda ocultar)
- Calificar cada jugada: buena / imprecisión / error / error grave
- Explicar por qué una jugada fue mala
- ~~Explicar por qué una jugada es buena~~ ✔ (reglas posicionales: desarrollo, centro, enroque, amenazas, defensa, columnas, peón pasado; y la idea que sigue según Stockfish)
- ~~Nombre de la apertura~~ ✔ (lista de Lichess, CC0, traducida al español; "Jugada de teoría")
- ~~Puzzles~~ ✔ (5.578 de Lichess, rating propio, por temas, el maestro explica los fallos; galería con filtros y repetir puzzles sin que cuente para el rating)
- ~~Lecciones de teoría~~ ✔ (11 lecciones con ejercicios: fundamentos, táctica, aperturas y finales; en `functions/lessons/data/lessons.json`)
- Más adelante: más lecciones, repertorio de aperturas

**Partidas**
- Guardar partidas
- Revisarlas jugada a jugada con análisis
- Importar/exportar PGN

**Extras (algún día)**
- Estadísticas y progreso
- Temas de tablero, sonidos, idioma

## Qué necesito

- Wails + Go + React (ya está)
- Stockfish: `D:\stockfish\stockfish-windows-x86-64-avx2.exe`, comunicarse por UCI
- Una sola librería de ajedrez en Go (ahora hay dos y no compila) → `notnil/chess`
- Componente de tablero para React (`react-chessboard` o similar)
- SQLite para guardar partidas (ya está empezado)

## Cosas a tener en cuenta

- Stockfish no explica, solo da números. Para las explicaciones: reglas propias (offline) o IA (online, cuesta). Empezar con reglas propias.
- Para publicar: Stockfish es GPL-3 → incluir su licencia y enlace al código. Teachess puede ser de pago/cerrado si Stockfish va como programa aparte (ver Decisiones).
- La versión AVX2 no va en PCs viejos → incluir también una genérica.
- La base de datos debería ir en `%APPDATA%` cuando la app esté instalada.
- Iniciar git.
- Puzzles: se regeneran con `tools/puzzlepick` desde `lichess_db_puzzle.csv.zst` (database.lichess.org). La descarga va fuera del repo (`D:\Programing\teachess-data`).

## Pendiente de arreglar en el código

- ~~`app.go`: dos librerías `chess`, falta `activeGames`, coronación por consola~~ (hecho en fase 1)
- ~~`InitDB` abre y cierra la conexión~~ (hecho: conexión compartida en `%APPDATA%\Teachess\teachess.db`)

## Orden aproximado

1. ~~Que compile y jugar una partida contra Stockfish~~ ✔
2. ~~Guardar y revisar partidas~~ ✔
3. ~~Maestro básico (pistas, calificar jugadas)~~ ✔ (explicaciones por reglas, sin IA)
4. Empaquetar y publicar
5. Lo demás — empezado: puzzles ✔, lecciones ✔, sonidos y ajustes ✔

## Dudas

- ¿Para principiantes o para todos los niveles?
  Para todos los niveles
- ¿Usar IA para las explicaciones?
  Tendiramos que evaluar si es conveniente la ia especializada, junto con una pequeña base de datos de jugadas para que sea especializada, pero deberia ser una ia pequeña y que corra en todos los dispositivos
- ¿Gratis / open source?
  Quisiera poder ganar dinero por este proyecto
- ¿Solo Windows?
  De momento

## Decisiones (a partir de las respuestas)

**Todos los niveles**
- Niveles del bot desde principiante (~400–800 Elo simulado) hasta máximo.
- El maestro adapta el detalle: al principiante le explica lo básico ("dejaste el caballo sin defender") y al avanzado le da líneas y evaluación.
- Preguntar el nivel al empezar (o estimarlo con 2–3 partidas).

**IA pequeña local**
- Los modelos pequeños (1–3B) **no saben ajedrez**: inventan jugadas y evaluaciones. No deben "pensar" la jugada.
- Enfoque: Stockfish + reglas en Go sacan los **hechos** (pieza colgada, horquilla, pierde material, mejor jugada era X). La IA solo los **redacta** en lenguaje natural según el nivel del usuario.
- La "base de datos de jugadas" sirve como apoyo: patrones tácticos, aperturas y explicaciones de ejemplo que se le pasan a la IA como contexto.
- Candidatos: Qwen 2.5 (0.5B / 1.5B, Apache 2.0), Phi (MIT), Llama 3.2 1B/3B (licencia propia, permite uso comercial). Ejecutar con llama.cpp, modelo cuantizado (~0.5–2 GB).
- Para que corra en todos los PCs: la IA es **opcional** (descarga aparte). Sin IA, las explicaciones salen de plantillas. Así la app funciona igual en PCs con poca RAM.
- Primero hacer las plantillas y después probar si la IA mejora lo suficiente como para compensar el tamaño.

**Ganar dinero**
- Se puede: la GPL no impide vender.
- Si Stockfish va como **programa aparte sin modificar** (proceso UCI), Teachess puede ser de código cerrado. Hay que incluir la licencia GPL de Stockfish y un enlace a su código fuente.
- **No usar librerías GPL** en la app (por ejemplo `chessground`). Usar alternativas permisivas: `react-chessboard` (MIT), `chess.js` (BSD), `notnil/chess` (MIT).
- Puzzles y aperturas de Lichess: CC0, se pueden usar comercialmente.
- Modelos de pago posibles: pago único, o gratis para jugar y de pago el maestro/lecciones (freemium). Microsoft Store gestiona los cobros y la firma del instalador.
- Antes de lanzar, revisar las licencias con alguien que sepa (esto no es asesoría legal).

**Solo Windows por ahora**
- Instalador con `wails build -nsis` o paquete para Microsoft Store.
- No cerrar la puerta a macOS/Linux: rutas y binario de Stockfish configurables, nada específico de Windows en la lógica.
