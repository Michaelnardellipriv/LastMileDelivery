import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;

import 'area_riservata.dart';
import 'auth/forgot_password_page.dart';
import 'auth/login_page.dart';
import 'auth/recupero_link.dart';
import 'store.dart';

/// Avvio comune a tutti gli entry point (main.dart, main_operatore.dart, main_corriere.dart).
/// Senza API_BASE (--dart-define) il backend lo sceglie `baseApi`: nella build web di rilascio
/// (immagine Docker, dietro l'Ingress o il gateway del DEV) lo stesso indirizzo della pagina, con
/// flutter run e fuori dal browser il backend locale (http://localhost:8080).
Future<void> avvia() async {
  WidgetsFlutterBinding.ensureInitialized();
  apiBase = baseApi(apiBase);
  await store.ripristina(); // se c'è un JWT valido salvato, si entra senza rifare il login
  runApp(const App());
}

Future<void> main() => avvia();

const _seed = Color(0xFF0B5FFF);

class App extends StatefulWidget {
  /// Solo per i test: server finto al posto della rete, passato a login, recupero password e area riservata.
  final http.Client? client;
  const App({super.key, this.client});
  @override
  State<App> createState() => _AppState();
}

class _AppState extends State<App> with WidgetsBindingObserver {
  final _navigatore = GlobalKey<NavigatorState>();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    tokenRecuperoDaLink.addListener(_tokenArrivato);
  }

  @override
  void dispose() {
    tokenRecuperoDaLink.removeListener(_tokenArrivato);
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  /// Un link di recupero arrivato mentre l'app gira (anche con l'utente già dentro): le schermate
  /// impilate sopra la home (dettagli, profilo...) coprirebbero la pagina "nuova password", quindi si chiudono.
  void _tokenArrivato() {
    if (tokenRecuperoDaLink.value != null) _navigatore.currentState?.popUntil((r) => r.isFirst);
  }

  /// L'app è già aperta e il sistema le passa un nuovo indirizzo (link profondo, URL del browser).
  @override
  Future<bool> didPushRouteInformation(RouteInformation routeInformation) async {
    final token = tokenRecuperoDaUri(routeInformation.uri);
    if (token == null) return false;
    tokenRecuperoDaLink.value = token;
    return true;
  }

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([store, tokenRecuperoDaLink]),
    builder: (_, __) => MaterialApp(
      navigatorKey: _navigatore,
      title: 'Veloce24',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(colorSchemeSeed: _seed, useMaterial3: true),
      darkTheme: ThemeData(colorSchemeSeed: _seed, brightness: Brightness.dark, useMaterial3: true),
      home: _home(),
    ),
  );

  /// Schermata iniziale. Un SOLO login (LoginPage); dopo il login `AreaRiservata` sceglie la pagina del ruolo.
  ///  1. link di recupero password → "nuova password" (ha la precedenza anche su una sessione aperta);
  ///  2. sessione col backend (JWT) → area del suo ruolo;
  ///  3. altrimenti → login.
  Widget _home() {
    final token = tokenRecuperoDaLink.value;
    if (token != null) {
      return ForgotPasswordPage(
        key: ValueKey('reset-da-link-$token'),
        tokenIniziale: token,
        client: widget.client,
        onConcluso: () => tokenRecuperoDaLink.value = null, // finito: si torna a login o area del ruolo
      );
    }
    final s = store.sessione;
    // chiave: la sessione del login (sid), che non cambia quando il token si rinnova
    if (s != null) return AreaRiservata(key: ValueKey(s.idSessione), apiBase: apiBase, sessione: s, client: widget.client);
    return LoginPage(client: widget.client);
  }
}
