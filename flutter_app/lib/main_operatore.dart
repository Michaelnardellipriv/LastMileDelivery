// Stessa app di main.dart (un solo login, poi la pagina del ruolo), con un nome di ingresso a parte:
//   flutter run -d chrome --web-port 5173 -t lib/main_operatore.dart --dart-define=API_BASE=http://localhost:8080
// È lo stesso ingresso di main_corriere.dart: la pagina che si apre dipende dal ruolo di chi fa il login.
import 'main.dart' show avvia;

// Senza API_BASE il backend lo sceglie avvia (main.dart): vedi baseApi in area_riservata.dart.
Future<void> main() => avvia();
