// flutter test test/store_test.dart — sessione di login nello Store (lib/store.dart), senza plugin:
// lo storage è MemoriaSessioneStorage, quindi niente disco e niente flutter_secure_storage.
import 'package:flutter_test/flutter_test.dart';
import 'package:veloce24_app/api.dart';
import 'package:veloce24_app/auth/session.dart';
import 'package:veloce24_app/store.dart';

Sessione _sessione({String token = 'tok-1', DateTime? scadeIl}) => Sessione(
      token: token,
      scadeIl: scadeIl ?? DateTime.utc(2099),
      idUtente: 1,
      idRuolo: 1,
      ruolo: RuoloApi.operatore,
      nome: 'Oscar',
      cognome: 'Operatore',
      email: 'operatore@test.it',
    );

void main() {
  late MemoriaSessioneStorage disco;
  late Store s;

  setUp(() {
    disco = MemoriaSessioneStorage();
    s = Store(storage: disco);
  });

  // happy path
  test('avviaSessione tiene la sessione in memoria, la salva e avvisa le schermate', () async {
    var avvisi = 0;
    s.addListener(() => avvisi++);
    s.avviso = 'sessione scaduta';
    await s.avviaSessione(_sessione());
    expect(s.sessione!.token, 'tok-1');
    expect((await disco.leggi())!.token, 'tok-1');
    expect(s.avviso, isNull);
    expect(avvisi, 1);
  });

  // happy path
  test('ripristina riprende la sessione salvata ancora valida', () async {
    await disco.salva(_sessione());
    await s.ripristina();
    expect(s.sessione!.email, 'operatore@test.it');
  });

  // edge
  test('ripristina scarta e cancella una sessione già scaduta', () async {
    await disco.salva(_sessione(scadeIl: DateTime.utc(2000)));
    await s.ripristina();
    expect(s.sessione, isNull);
    expect(await disco.leggi(), isNull);
  });

  // happy path
  test('aggiornaToken sostituisce il token e lo salva, senza avvisare le schermate', () async {
    await s.avviaSessione(_sessione());
    var avvisi = 0;
    s.addListener(() => avvisi++);
    await s.aggiornaToken('tok-2', DateTime.utc(2099));
    expect(s.sessione!.token, 'tok-2');
    expect((await disco.leggi())!.token, 'tok-2');
    expect(avvisi, 0);
  });

  // negativo
  test('aggiornaToken senza sessione non crea una sessione dal nulla', () async {
    await s.aggiornaToken('tok-orfano', DateTime.utc(2099));
    expect(s.sessione, isNull);
    expect(await disco.leggi(), isNull);
  });

  // happy path (logout)
  test('esci azzera la sessione, cancella il token salvato e lascia il messaggio per il login', () async {
    await s.avviaSessione(_sessione());
    await s.esci(avviso: 'sessione scaduta');
    expect(s.sessione, isNull);
    expect(await disco.leggi(), isNull);
    expect(s.avviso, 'sessione scaduta');
  });
}
