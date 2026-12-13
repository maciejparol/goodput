import type { TestFailure } from "./measure/speedtest";

const en = {
  test: "Speed test",
  start: "Start",
  again: "Run again",
  stop: "Stop",
  ping: "Ping",
  download: "Download",
  upload: "Upload",
  failures: {
    refused: "Could not open a WebSocket. Check the proxy's settings.",
    busy: "Too many tests are running. Try again in a minute.",
    interrupted: "The connection broke. Try again.",
    notLoaded: "A part of the page did not load. Reload the page.",
  } satisfies Record<TestFailure, string>,
  notSaved: "The result was not saved.",
  requestFailed: "The server is not responding.",

  history: "Recent tests",
  historyEmpty: "No tests yet.",
  exportCsv: "Export CSV",
  showOlder: "Show older",
  device: "Device",
  unknownDevice: "Unknown device",
  address: "IP address",
  jitter: "Jitter",
  pingDownload: "Ping while downloading",
  pingUpload: "Ping while uploading",
  remove: "Delete result",
  confirmRemove: "Delete this result?",

  signIn: "Sign in",
  signOut: "Sign out",
  username: "Username",
  password: "Password",
  cancel: "Cancel",
  wrongCredentials: "Wrong username or password.",
  tooManyAttempts: "Too many attempts. Try again in five minutes.",
};

const pl: typeof en = {
  test: "Test prędkości",
  start: "Start",
  again: "Jeszcze raz",
  stop: "Przerwij",
  ping: "Ping",
  download: "Pobieranie",
  upload: "Wysyłanie",
  failures: {
    refused: "Nie udało się otworzyć WebSocketa. Sprawdź ustawienia proxy.",
    busy: "Trwa zbyt wiele testów. Spróbuj za minutę.",
    interrupted: "Połączenie zerwane. Spróbuj ponownie.",
    notLoaded: "Część strony się nie wczytała. Odśwież stronę.",
  },
  notSaved: "Wynik się nie zapisał.",
  requestFailed: "Serwer nie odpowiada.",

  history: "Ostatnie testy",
  historyEmpty: "Jeszcze nic tu nie ma.",
  exportCsv: "Eksportuj CSV",
  showOlder: "Pokaż starsze",
  device: "Urządzenie",
  unknownDevice: "Nieznane urządzenie",
  address: "Adres IP",
  jitter: "Wahania pingu",
  pingDownload: "Ping przy pobieraniu",
  pingUpload: "Ping przy wysyłaniu",
  remove: "Usuń wynik",
  confirmRemove: "Usunąć ten wynik?",

  signIn: "Zaloguj się",
  signOut: "Wyloguj się",
  username: "Użytkownik",
  password: "Hasło",
  cancel: "Anuluj",
  wrongCredentials: "Zły użytkownik lub hasło.",
  tooManyAttempts: "Za dużo prób. Spróbuj za pięć minut.",
};

const languages = { en, pl };

function preferredLanguage(): keyof typeof languages {
  for (const tag of navigator.languages) {
    const [language] = tag.split("-");
    if (language === "pl" || language === "en") return language;
  }
  return "en";
}

export const language = preferredLanguage();
export const t = languages[language];
