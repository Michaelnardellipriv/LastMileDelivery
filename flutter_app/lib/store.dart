// Stato dell'app condiviso tra le schermate: indirizzo del backend e sessione di login (JWT).
import 'package:flutter/foundation.dart';
import 'api.dart';
import './auth/session.dart';

/// Indirizzo del backend. Con `--dart-define=API_BASE=...` vale quello (es. con flutter run
/// `http://localhost:8080`, sull'emulatore Android `http://10.0.2.2:8080`). Se manca, `avvia`
/// (main.dart) lo imposta all'avvio con `baseApi` (area_riservata.dart): nella build web di
/// rilascio lo stesso indirizzo della pagina, altrimenti il backend locale.
String apiBase = const String.fromEnvironment('API_BASE');

String fd(DateTime d) {
  String p(int n) => n.toString().padLeft(2, '0');
  return '${p(d.day)}/${p(d.month)}/${d.year} ${p(d.hour)}:${p(d.minute)}';
}

class Store extends ChangeNotifier {
  // ───────── Sessione di login (JWT) ─────────
  // `sessione` != null → utente autenticato sul backend (token in memoria + storage sicuro).
  SessioneStorage _storage;
  Sessione? sessione;
  String? avviso; // messaggio da mostrare una volta nel login (es. "sessione scaduta")

  @visibleForTesting
  void usaStorage(SessioneStorage storage) => _storage = storage;
  Store({SessioneStorage? storage}) : _storage = storage ?? SecureSessioneStorage();

  /// All'avvio: recupera il JWT salvato, scartandolo se è già scaduto (`scade_il`).
  Future<void> ripristina() async {
    final s = await _storage.leggi();
    if (s == null) return;
    if (s.scaduta) return _storage.cancella();
    sessione = s;
  }

  /// Dopo un login riuscito (risposta di POST /api/auth/login): tiene la sessione in memoria,
  /// la salva cifrata e fa rifare la home dell'app (routing per `ruolo`).
  Future<void> avviaSessione(Sessione s) async {
    await _storage.salva(s);
    sessione = s;
    avviso = null;
    notifyListeners();
  }

  /// Token rinnovato dall'area riservata: si tiene in memoria e sul dispositivo (un ricaricamento
  /// della pagina riparte da questo). Niente notifyListeners: la sessione è la stessa.
  Future<void> aggiornaToken(String token, DateTime? scadeIl) async {
    final s = sessione;
    if (s == null) return;
    sessione = s.conToken(token, scadeIl);
    await _storage.salva(sessione!);
  }

  /// Logout: azzera la sessione e cancella il token dal dispositivo.
  Future<void> esci({String? avviso}) async {
    sessione = null;
    this.avviso = avviso;
    notifyListeners();
    await _storage.cancella();
  }
}

final store = Store();
