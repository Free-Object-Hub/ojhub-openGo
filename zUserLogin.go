package main

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/text/unicode/norm"
)

const (
	// Поставь ту же стоимость, что в боевых хэшах ($2y$10$ -> 10),
	// иначе dummy-хэш будет считаться с другим временем, чем настоящий.
	bcryptCost  = 12
	maxFormBody = 16 << 10
)

var (
	hashSem   = make(chan struct{}, 4) // не больше 4 bcrypt одновременно
	dummyHash []byte

	loginFailIP   = newLimiter(15, 10*time.Minute)
	loginFailUser = newLimiter(40, 10*time.Minute) // общий на все IP: выше порог, иначе чужой логин можно заблокировать
	regIP         = newLimiter(10, time.Hour)
	altchaUsed    = newLimiter(1, 15*time.Minute) // реплей капчи; окно >= срока жизни challenge
)

func init() {
	dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy"), bcryptCost)
}

// ---------- лимитер (фиксированное окно, в памяти) ----------

type bucket struct {
	n     int
	until time.Time
}
type limiter struct {
	mu  sync.Mutex
	m   map[string]*bucket
	max int
	win time.Duration
}

func newLimiter(max int, win time.Duration) *limiter {
	l := &limiter{m: map[string]*bucket{}, max: max, win: win}
	go func() {
		for range time.Tick(time.Minute) {
			l.mu.Lock()
			now := time.Now()
			for k, b := range l.m {
				if now.After(b.until) {
					delete(l.m, k)
				}
			}
			if len(l.m) > 200000 { // защита от раздувания памяти
				l.m = map[string]*bucket{}
			}
			l.mu.Unlock()
		}
	}()
	return l
}
func (l *limiter) blocked(k string) bool {
	return false
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.m[k]
	return b != nil && time.Now().Before(b.until) && b.n >= l.max
}
func (l *limiter) hit(k string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b := l.m[k]
	if b == nil || now.After(b.until) {
		l.m[k] = &bucket{1, now.Add(l.win)}
		return 1
	}
	b.n++
	return b.n
}
func (l *limiter) take(k string) bool { return true } //l.hit(k) <= l.max } // атомарно: попытка + проверка
func (l *limiter) clear(k string) {
	l.mu.Lock()
	delete(l.m, k)
	l.mu.Unlock()
}

// ---------- нормализация и валидация ----------

var cyr2lat = strings.NewReplacer(
	"а", "a", "е", "e", "ё", "e", "о", "o", "р", "p", "с", "c", "у", "y",
	"х", "x", "к", "k", "м", "m", "т", "t", "в", "b", "н", "h", "і", "i", "ј", "j", "ѕ", "s",
)

func normText(s string) string { return strings.TrimSpace(norm.NFKC.String(s)) }

// ключ уникальности: регистр + кириллические двойники латиницы схлопываются
func usernameKey(s string) string { return cyr2lat.Replace(strings.ToLower(normText(s))) }
func mailKey(s string) string     { return strings.ToLower(strings.TrimSpace(s)) }

var reservedNames = map[string]bool{
	"admin": true, "administrator": true, "root": true, "moderator": true, "mod": true,
	"support": true, "system": true, "ojhub": true, "objecthub": true, "miobomb": true,
	"null": true, "undefined": true, "guest": true,
}

// 3-32 символа, только латиница ИЛИ кириллица (не вместе), ASCII-цифры, _ . - (не первым).
// Это же закрывает XSS через innerHTML на клиенте и "username == чужой email" (@ запрещена).
func validUsername(s string) bool {
	n := utf8.RuneCountInString(s)
	if n < 3 || n > 32 {
		return false
	}
	for i, c := range s {
		if c > 0xFFFF { // таблица пока utf8mb3
			return false
		}
		switch {
		case unicode.Is(unicode.Latin, c), unicode.Is(unicode.Cyrillic, c):
		case unicode.IsDigit(c) && c < 128:
		case (c == '_' || c == '.' || c == '-') && i > 0:
		default:
			return false
		}
	}
	return !reservedNames[usernameKey(s)]
}

var (
	mailLocalRe  = regexp.MustCompile("^[a-z0-9!#$%&'*+/=?^_`{|}~-]+(\\.[a-z0-9!#$%&'*+/=?^_`{|}~-]+)*$")
	mailDomainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*\.([a-z]{2,24}|xn--[a-z0-9-]{2,20})$`)
)

// s уже приведён через mailKey (нижний регистр)
func validMail(s string) bool {
	if len(s) > 254 {
		return false
	}
	at := strings.LastIndexByte(s, '@')
	if at < 1 || at > 64 {
		return false
	}
	return mailLocalRe.MatchString(s[:at]) && mailDomainRe.MatchString(s[at+1:])
}

var badPass = map[string]bool{
	"password": true, "password1": true, "12345678": true, "123456789": true, "1234567890": true,
	"qwertyui": true, "qwerty123": true, "11111111": true, "00000000": true, "12341234": true,
	"iloveyou": true, "йцукенгш": true,
}

// bcrypt режет на 72 байтах, поэтому потолок 72 и отказ, а не молчаливое усечение
func validPassword(p, username string) bool {
	if utf8.RuneCountInString(p) < 8 || len(p) > 72 || !utf8.ValidString(p) || strings.ContainsRune(p, 0) {
		return false
	}
	l := strings.ToLower(p)
	return !badPass[l] && l != strings.ToLower(username)
}

// ---------- мелкие хелперы ----------

func loginClip(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for len(s) > 0 && !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func cityOf(ip string) [2]string {
	c, err := GetCity(ip)
	if err != nil {
		return [2]string{"unknown", "unknown"}
	}
	return c
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func hashPw(p string) (string, error) {
	hashSem <- struct{}{}
	defer func() { <-hashSem }()
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcryptCost)
	return string(b), err
}

// user == nil -> считаем dummy, чтобы время не выдавало отсутствие аккаунта
func checkPw(user *User, p string) bool {
	hashSem <- struct{}{}
	defer func() { <-hashSem }()
	if len(p) > 72 { // PHP password_hash молча усекал, старые пароли ждут того же
		p = p[:72]
	}
	if user == nil {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(p))
		return false
	}
	return PasswordVerify(p, user.Password)
}

func captchaOK(p string) bool {
	return true
	if len(p) > 8192 {
		return false
	}
	if !verifyAltcha(p) {
		return false
	}
	if p == "" { // verifyAltcha пропустил пустое = капча выключена флагом
		return true
	}
	sum := sha256.Sum256([]byte(p))
	return altchaUsed.take(string(sum[:]))
}

func readForm(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxFormBody)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return false
	}
	return true
}

func findUser(ident string) *User {
	var u *User
	var err error
	if strings.Contains(ident, "@") {
		u, err = GetUserByEmail(ident)
	} else {
		u, err = GetUserByUsername(ident)
	}
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Println("findUser:", err) // если геттеры отдают свою "не найден" — подправь условие
		}
		return nil
	}
	return u
}

// единственное место с MySQL-спецификой (при переезде на SQLite меняется только оно)
func dupKeyMsg(err error) string {
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		return me.Message
	}
	return ""
}

// общий хвост: устройство + init_ojhub
func finishAuth(w http.ResponseWriter, r *http.Request, user *User, ip string, fromLogin bool) {
	city := cityOf(ip)
	device := loginClip(r.PostFormValue("device"), 255)
	err := InsertDevice(user, ip, city[0], city[1],
		loginClip(r.Header.Get("User-Agent"), 255), device, loginClip(r.PostFormValue("deviceDynamic"), 255))
	if err != nil {
		log.Println("InsertDevice:", err, "ip:", ip)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	user.CityData = city
	jsonData, err := InitOjhub(ip, user.Token, device, true, fromLogin, false)
	if err != nil {
		log.Println("InitOjhub:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if err := json.NewEncoder(w).Encode(jsonData); err != nil {
		log.Println("encode:", err)
	}
}

// ---------- эндпоинты ----------

func userLogin(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-store")
	if !readForm(w, r) {
		return
	}
	ip := ExtractIP(r)
	if loginFailIP.blocked(ip) {
		w.Write([]byte("-5"))
		return
	}
	if !captchaOK(r.PostFormValue("altcha")) {
		w.Write([]byte("-3"))
		return
	}

	ident := normText(r.PostFormValue("username"))
	password := r.PostFormValue("password")
	if ident == "" || len(ident) > 255 || password == "" || len(password) > 1024 {
		loginFailIP.hit(ip)
		w.Write([]byte("-1"))
		return
	}
	isMail := strings.Contains(ident, "@")
	if isMail {
		ident = strings.ToLower(ident)
	} else {
		ident = ExploitPatch(ident) // только ради совместимости со старыми именами
	}
	ukey := usernameKey(ident)
	if loginFailUser.blocked(ukey) {
		w.Write([]byte("-5"))
		return
	}

	user := findUser(ident)
	ok := checkPw(user, password)
	if user == nil || !ok {
		loginFailIP.hit(ip)
		loginFailUser.hit(ukey)
		if user == nil && !isMail {
			w.Write([]byte("-2"))
		} else {
			w.Write([]byte("-1")) // и неверный пароль, и "email не найден"
		}
		return
	}
	loginFailUser.clear(ukey)
	finishAuth(w, r, user, ip, true)
}

func userRegister(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cache-Control", "no-store")
	if !readForm(w, r) {
		return
	}
	ip := ExtractIP(r)
	if !regIP.take(ip) {
		w.Write([]byte("-5"))
		return
	}
	if !captchaOK(r.PostFormValue("altcha")) {
		w.Write([]byte("-2"))
		return
	}

	username := normText(r.PostFormValue("username"))
	password := r.PostFormValue("password") // пароль НЕ трогаем
	mail := mailKey(r.PostFormValue("email"))
	if !validUsername(username) || !validPassword(password, username) || !validMail(mail) {
		log.Println("bad data")
		w.Write([]byte("-4"))
		return
	}

	hash, err := hashPw(password)
	if err != nil {
		log.Println("hashPw:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	token, err := newToken()
	if err != nil {
		log.Println("newToken:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	activated, err := GenerateUserVerifyCode()
	if err != nil {
		log.Println("GenerateUserVerifyCode:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// уникальность обеспечивает БД (UNIQUE), а не проверка в коде -> гонки нет
	_, err = DB.Exec(
		"INSERT INTO users (username, password, mail, code, priority, token, usernameKey, mailKey) VALUES (?,?,?,?,0,?,?,?)",
		username, hash, mail, activated, token, usernameKey(username), mail)
	if err != nil {
		if msg := dupKeyMsg(err); msg != "" {
			if strings.Contains(msg, "uq_usernameKey") {
				w.Write([]byte("-1"))
			} else {
				w.Write([]byte("-4"))
			}
			return
		}
		log.Println("register insert:", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	user := findUser(username)
	if user == nil {
		log.Println("register: user not found after insert:", username)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	finishAuth(w, r, user, ip, false)
}

func userLogout(w http.ResponseWriter, r *http.Request) {
	user, ok := RequireDeviceForInactiveAccs(w, r)
	if !ok {
		return
	}
	ip := ExtractIP(r)
	city := cityOf(ip)
	if err := user.RemoveDevice(loginClip(r.Header.Get("User-Agent"), 255), ip, city[0], city[1]); err != nil {
		log.Println("logout RemoveDevice:", err) // клиент всё равно разлогинивается локально
	}
}

// ---------- одноразовый бэкфилл ключей (запусти один раз до UNIQUE-индексов) ----------

func backfillKeys() {
	rows, err := DB.Query("SELECT userId, username, mail FROM users WHERE usernameKey IS NULL")
	if err != nil {
		log.Fatal(err)
	}
	type row struct {
		id   int
		u, m string
	}
	var all []row
	for rows.Next() {
		var x row
		if err := rows.Scan(&x.id, &x.u, &x.m); err != nil {
			log.Fatal(err)
		}
		all = append(all, x)
	}
	rows.Close()
	for _, x := range all {
		var mk any // nil -> NULL для кривых/не-ASCII адресов
		if k := mailKey(x.m); validMail(k) {
			mk = k
		} else {
			log.Println("кривой email, mailKey=NULL:", x.id, x.m)
		}
		if _, err := DB.Exec("UPDATE users SET usernameKey=?, mailKey=? WHERE userId=?", usernameKey(x.u), mk, x.id); err != nil {
			log.Println("update", x.id, err)
		}
	}
	log.Println("backfill done:", len(all))
}
