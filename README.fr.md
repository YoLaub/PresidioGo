# PresidioGo

*[English version](README.md)*

Bibliothèque Go de **détection** (analyzer) et d'**anonymisation** (anonymizer) de
données personnelles (PII) dans du texte. Refonte Go idiomatique du cœur de
[Presidio](https://github.com/data-privacy-stack/presidio) (MIT), pensée pour être
importée comme module dans un projet Go — pas comme un microservice à déployer.

```go
eng, _ := analyzer.New(analyzer.WithRegistry(registry.Default("fr")))
results, _ := eng.Analyze(ctx, "Contact : jean@exemple.fr", analyzer.MinScore(0.4))

out, _ := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
    "DEFAULT": anonymizer.Replace("<PII>"),
})
```

## Ce que fait PresidioGo

Le pipeline complet tient en deux moteurs :

1. **Analyzer** — parcourt le texte avec des *recognizers* (regex + validation par
   checksum, et NER optionnel) enregistrés par langue dans un *registry*. Chaque
   résultat porte un type d'entité, une position `[Start:End]` **en runes** (sûre
   avec accents et emoji), un score et une explication. Un *boost contextuel*
   augmente le score quand un mot de contexte (« iban », « carte », « ssn »…)
   précède l'entité ; un seuil `MinScore` filtre le bruit.
2. **Anonymizer** — remplace les spans détectés selon un opérateur choisi par
   entité : `Replace`, `Redact`, `Mask`, `Hash`, `Keep`, `Custom`, ou
   `Encrypt`/`Decrypt` (AES-GCM, avec `Deanonymize` pour le round-trip). Les
   chevauchements sont résolus avant substitution : l'entité au meilleur score gagne.

Un match regex peut être **validé** (checksum OK → score maximal), **invalidé**
(checksum KO → rejeté) ou laissé au score du pattern — exactement la sémantique
de Presidio.

![Pipeline PresidioGo : le texte passe par le registry, les recognizers en parallèle, le boost contextuel et le filtrage, puis l'anonymizer applique un opérateur par entité — le tout dans le processus Go](docs/assets/pipeline.svg)

### Exemple réel, vérifié à chaque build

Ce n'est pas une sortie retouchée : elle est produite par
`go run ./examples/showcase`, et le test `examples/showcase` la compare
octet par octet à `examples/showcase/testdata/output.golden` en CI. Si le
comportement de la bibliothèque change, le build casse. Toutes les valeurs sont
synthétiques (checksums calculés, numéro de fiction ARCEP, IP de documentation).

Entrée :

> Bonjour, je m'appelle Claire Dubois, née le 14/03/1990. Mon numéro de sécurité sociale : 2 90 03 75 056 412 54. Pour le remboursement, mon IBAN est FR76 3000 1000 6400 0123 4567 831 et ma carte 4012 8888 8888 1881. Vous pouvez me joindre au 01 99 00 12 34 ou à claire.dubois@example.org. Mon entreprise (SIREN 732 829 320) a immatriculé le véhicule AB-123-CD. Dernière connexion depuis 192.0.2.44.

Sortie anonymisée (carte masquée sauf les 4 derniers chiffres, le reste remplacé
par son type) :

> Bonjour, je m'appelle Claire Dubois, née le <DATE_TIME>. Mon numéro de sécurité sociale : <FR_NIR>. Pour le remboursement, mon IBAN est <IBAN_CODE> et ma carte ***************1881. Vous pouvez me joindre au <FR_PHONE_NUMBER> ou à <EMAIL_ADDRESS>. Mon entreprise (SIREN <FR_SIREN>) a immatriculé le véhicule <FR_LICENSE_PLATE>. Dernière connexion depuis <IP_ADDRESS>.

Détections (type, position en runes, score, recognizer) :

```text
DATE_TIME         [ 44: 54] 0.60  "14/03/1990"                         DateRecognizer
FR_NIR            [ 89:110] 1.00  "2 90 03 75 056 412 54"              FrNirRecognizer, context +0.35
IBAN_CODE         [148:181] 1.00  "FR76 3000 1000 6400 0123 4567 831"  IbanRecognizer, context +0.35
CREDIT_CARD       [194:213] 1.00  "4012 8888 8888 1881"                CreditCardRecognizer
FR_PHONE_NUMBER   [241:255] 0.75  "01 99 00 12 34"                     FrPhoneRecognizer, context +0.35
PHONE_NUMBER      [241:255] 0.40  "01 99 00 12 34"                     PhoneRecognizer
EMAIL_ADDRESS     [261:286] 0.50  "claire.dubois@example.org"          EmailRecognizer
URL               [275:286] 0.50  "example.org"                        UrlRecognizer
FR_SIREN          [310:321] 1.00  "732 829 320"                        FrSirenRecognizer, context +0.35
FR_LICENSE_PLATE  [349:358] 0.75  "AB-123-CD"                          FrLicensePlateRecognizer, context +0.35
IP_ADDRESS        [386:396] 0.60  "192.0.2.44"                         IpRecognizer
```

Le nom « Claire Dubois » n'est pas détecté : les noms demandent le NER
optionnel (tag `onnx`). Les chevauchements sont tranchés par le score :
`FR_PHONE_NUMBER` (0,75) l'emporte sur `PHONE_NUMBER` (0,40), et l'email
englobe l'URL `example.org`.

### Entités supportées

| Groupe | Entités |
|---|---|
| Génériques | `CREDIT_CARD` (Luhn), `EMAIL_ADDRESS`, `IBAN_CODE` (mod-97), `IP_ADDRESS` (v4/v6), `URL`, `MAC_ADDRESS`, `CRYPTO` (base58check, bech32), `PHONE_NUMBER` (règles libphonenumber, multi-pays), `DATE_TIME` (dont ISO 8601), `UUID` |
| États-Unis | `US_SSN`, `US_ITIN`, `US_PASSPORT`, `US_DRIVER_LICENSE`, `US_BANK_NUMBER`, `ABA_ROUTING_NUMBER`, `US_NPI` (Luhn), `US_MBI`, `MEDICAL_LICENSE` (DEA) |
| Royaume-Uni | `UK_NHS` (mod-11) |
| France | `FR_NIR` (clé 97, Corse incluse), `FR_SIREN`, `FR_SIRET` (Luhn), `FR_LICENSE_PLATE` (SIV et FNI), `FR_PHONE_NUMBER` |
| Allemagne | `DE_TAX_ID` (MOD 11,10), `DE_TAX_NUMBER`, `DE_PASSPORT` et `DE_ID_CARD` (ICAO 9303), `DE_SOCIAL_SECURITY` (VKVV), `DE_HEALTH_INSURANCE` (SGB V), `DE_KFZ`, `DE_HANDELSREGISTER`, `DE_PLZ`, `DE_LANR`, `DE_BSNR`, `DE_VAT_ID`, `DE_FUEHRERSCHEIN` |
| Espagne | `ES_NIF` et `ES_NIE` (lettre de contrôle mod 23), `ES_PASSPORT` (désactivé par défaut, comme chez Presidio) |
| Italie | `IT_FISCAL_CODE` (caractère de contrôle), `IT_VAT_CODE` (chiffre de contrôle), `IT_DRIVER_LICENSE`, `IT_IDENTITY_CARD`, `IT_PASSPORT` |
| NER (opt-in) | `PERSON`, `LOCATION`, `ORGANIZATION`, `NRP` via BERT-NER (ONNX) |

`registry.Default("en", "fr", "de", "es", "it")` assemble génériques + recognizers de chaque
langue demandée (Presidio livre ses recognizers allemands désactivés ; ici,
demander `"de"` suffit ; pour `"es"`, NIF et NIE comme chez Presidio, le passeport
via `es.NewPassport`). Ajouter un recognizer maison = implémenter une petite interface et
l'enregistrer.

## Pourquoi un portage Go ?

Presidio est une excellente référence, mais c'est un **service Python** : pour
l'utiliser depuis un backend Go il faut déployer un conteneur, gérer un runtime
Python + spaCy, et payer un aller-retour HTTP par analyse. PresidioGo inverse
le modèle :

- **Une bibliothèque, pas un service.** `go get`, un import, zéro
  infrastructure. L'analyse se fait dans le processus, sans latence réseau ni
  sérialisation.
- **100 % Go pur par défaut.** Sans le tag `onnx`, aucune dépendance cgo ni
  binaire externe : la lib se cross-compile et s'embarque dans un binaire
  statique unique (CLI, Lambda, sidecar…).
- **Rapide.** Regex RE2 en temps linéaire garanti, recognizers exécutés en
  parallèle (goroutines). Sur le même texte de 26 Ko, comparé à l'image
  officielle `presidio-analyzer` 2.2.366 : **98 ms sur un seul cœur contre
  ~655 ms pour Presidio** (~6,5×, Python n'utilisant qu'un cœur), et 28 ms sur
  10 cœurs. Méthode et chiffres complets : [`docs/benchmark.md`](docs/benchmark.md).
- **Fidèle à l'original.** Les patterns et règles de validation sont extraits du
  code Python (par AST, pas retranscrits à la main) et un corpus oracle
  (`internal/testdata/oracle.jsonl`) issu des tests de Presidio verrouille la
  non-régression. Le harness E2E compare span par span avec le service
  Presidio officiel, à tous les niveaux de score : **81/81 spans identiques**,
  plus 39/39 sur un corpus Unicode (lettres accentuées ou cyrilliques collées aux
  valeurs, espaces insécables, chiffres non ASCII, emails accentués). Seul écart, voulu :
  PresidioGo trouve aussi les cartes et IBAN groupés par des espaces insécables,
  que Presidio rate. Toutes les
  entités non-NER du service anglais par défaut sont couvertes. Les 13
  recognizers allemands donnent les mêmes types, positions et scores que ceux de
  Presidio sur 46/46 textes, les 3 espagnols sur 16/16, les 5 italiens sur 20/20.
  Détail par entité : [`docs/compatibility.md`](docs/compatibility.md).
- **NER maîtrisé.** Là où Presidio embarque spaCy, PresidioGo propose un NER
  opt-in : tokenizer WordPiece et agrégation BIO en pur Go, inférence
  BERT-NER via ONNX Runtime uniquement si vous activez le tag de build.

## Limites (à connaître avant de l'adopter)

- **API figée depuis v1.0.0** : un changement cassant passerait par un module v2 (voir `CHANGELOG.md`).
- **Couverture pays** : génériques, États-Unis, Royaume-Uni (NHS), France,
  Allemagne, Espagne et Italie. Les autres pays que Presidio propose (Pologne,
  Finlande, Suède…) ne sont pas encore portés.
- **Téléphone** : niveaux de tolérance POSSIBLE et VALID seulement (VALID est le
  défaut de Presidio). Chercher dans les 8 régions par défaut coûte cher en
  mémoire ; `generic.WithPhoneRegions("FR")` réduit ce coût d'environ 8×.
- **Contexte** : même fenêtre que Presidio (boost +0,35, 5 mots avant
  l'entité sans compter les mots vides de spaCy, recherche par sous-chaîne mot
  par mot), mais sur les mots tels qu'écrits alors que Presidio cherche dans
  les lemmes de spaCy. La sous-chaîne couvre les pluriels réguliers (« cartes »
  contient « carte ») ; une forme irrégulière peut ne pas déclencher le boost.
  Le découpage en mots imite celui de spaCy (tirets, `/`, apostrophes selon la
  langue) sans être identique. Mesuré contre Presidio : 38/38 textes anglais et
  30/31 allemands, 16/16 espagnols et 17/19 italiens reçoivent le même boost
  (en italien, les pluriels comme « patenti » ou « passaporti » ne contiennent
  pas le mot de contexte, alors que leur lemme si).
- **NER** : modèle BERT via ONNX au lieu de spaCy ; les entités ont les mêmes
  noms mais ne sont pas comparées span par span.

## Europe et RGPD

PresidioGo est un outil qui aide à protéger des données personnelles ; il ne
rend pas un traitement conforme à lui seul. Ce qu'il apporte, et ce qu'il ne
fait pas :

- **Les données restent chez vous.** L'analyse tourne dans votre processus :
  aucun envoi à un service tiers pour cette étape. C'est cohérent avec la
  protection des données dès la conception (art. 25) et la sécurité du
  traitement (art. 32).
- **Pseudonymiser n'est pas anonymiser.** `Replace`, `Mask` et `Redact` retirent
  la valeur du texte. `Encrypt` est réversible avec la clé. `Hash` ajoute à
  chaque entité un sel aléatoire de 32 octets, comme Presidio : on ne retrouve
  pas un téléphone ou un NIR en essayant toutes les possibilités.
  `HashWithSalt` donne un résultat stable (utile pour relier les documents d'une
  même personne) ; le sel doit alors rester secret. Une donnée pseudonymisée reste une
  donnée personnelle au sens du RGPD (considérant 26) ; seule une anonymisation
  irréversible la fait sortir du champ du règlement.
- **LLM** : `Pseudonymize` cache les identifiants directs au fournisseur du LLM
  et `Restore` les remet dans sa réponse. Le fournisseur voit `<PERSON_1>`, pas
  le nom ; vous détenez toujours une donnée personnelle, dans le coffre.
- **Responsabilité** (art. 5(2), 30) : `result.Audit()` compte ce qui a été masqué,
  par type d.entité et par opérateur, sans valeur ni position : il peut aller
  dans les logs ou dans un rapport périodique (`Audit.Add` additionne les appels).
- **La détection n'est pas exhaustive.** Regex et checksums ne voient que ce qui
  a un format. Un nom (sans le NER), une adresse postale ou une donnée de santé
  écrite en toutes lettres passent à travers. Pour les données sensibles
  (art. 9), prévoyez d'autres contrôles.
  Taux mesurés par entité sur du texte français (en anglais) : [docs/detection-rates.md](docs/detection-rates.md).
- **France** : NIR, SIREN, SIRET, plaques et téléphones français, absents de
  Presidio. L'usage du NIR est strictement encadré en France : le détecter aide
  à le repérer là où il ne devrait pas être (logs, tickets, exports).
- **Allemagne** : les 13 recognizers de Presidio (Steuer-ID, Personalausweis,
  Rentenversicherungsnummer, KVNR, plaques, USt-IdNr…), avec leurs checksums.
- **Espagne** : NIF (DNI) et NIE avec leur lettre de contrôle, et le passeport.
- **Italie** : codice fiscale et partita IVA avec leur contrôle, permis de
  conduire, carte d'identité (papier et CIE) et passeport.
- **Reste de l'Europe** : couvert seulement pour l'IBAN (tous pays) et les
  téléphones (régions DE et FR par défaut, et tout numéro au format
  international `+CC`). Presidio propose aussi la Pologne, la Finlande et la
  Suède : ce sont les prochains candidats au portage.

Cette section décrit le fonctionnement de l'outil ; ce n'est pas un avis
juridique.

## Installation

Go ≥ 1.26.

```sh
go get github.com/YoLaub/PresidioGo
```

C'est tout pour l'usage par défaut (regex + checksums + contexte, pur Go).

### Démarrage rapide

```go
package main

import (
    "context"
    "fmt"

    "github.com/YoLaub/PresidioGo/analyzer"
    "github.com/YoLaub/PresidioGo/anonymizer"
    "github.com/YoLaub/PresidioGo/registry"
)

func main() {
    eng, err := analyzer.New(
        analyzer.WithRegistry(registry.Default("fr")),
        analyzer.WithDefaultLanguage("fr"),
    )
    if err != nil {
        panic(err)
    }

    text := "Email : info@presidio.site, carte 4012-8888-8888-1881, IBAN GB29NWBK60161331926819"

    results, _ := eng.Analyze(context.Background(), text, analyzer.MinScore(0.4))

    out, _ := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
        "CREDIT_CARD": anonymizer.Mask('*', 15, false),
        "DEFAULT":     anonymizer.Replace("<PII>"),
    })
    fmt.Println(out.Text)
}
```

Exemple complet exécutable : `go run ./examples/basic`.

### Pseudonymiser avant un LLM

Pour envoyer un texte à un LLM sans les données personnelles, utiliser
`Pseudonymize` avec un `Vault`. Une même valeur garde le même pseudonyme
(`<PERSON_1>`) pendant toute la conversation, le LLM peut donc encore savoir
qui est qui, et `Restore` remet les vraies valeurs dans sa réponse, où
qu'elles soient :

```go
vault := anonymizer.NewVault() // un par conversation
out, _ := anonymizer.New().Pseudonymize(text, results, vault)
// envoyer out.Text au LLM… puis :
fmt.Println(vault.Restore(answer))
```

Le coffre garde les valeurs d'origine en mémoire. `vault.Seal(key)` et
`anonymizer.OpenVault(sealed, key)` le stockent chiffré (AES-GCM) entre deux
requêtes. La correspondance est exacte : `06 12 34 56 78` et `0612345678`
reçoivent deux pseudonymes.

### NER (optionnel, tag `onnx`)

Le NER ajoute la détection de personnes, lieux et organisations via
BERT-NER (modèle quantisé int8, ~110 Mo). Il nécessite cgo et ONNX Runtime :

```sh
# 1. Télécharger le modèle + onnxruntime 1.26.x (Linux x64, macOS)
./scripts/download-model.sh               # modèle anglais, ou scripts/download-model.ps1 sous Windows
./scripts/download-model.sh multilingual  # français et 9 autres langues (~180 Mo)

# 2. Indiquer la bibliothèque ONNX Runtime
export ONNXRUNTIME_LIB=/chemin/vers/libonnxruntime.so

# 3. Compiler avec le tag
go build -tags onnx ./...
go run -tags onnx ./examples/ner
```

Pour du texte français, prendre le modèle multilingue (`onnx.New("models/bert-ner-multilingual")`) :
sur le [corpus français](docs/detection-rates.md), il masque 89 % des noms au
lieu de 82 %, et étiquette à tort 8 mots ordinaires comme organisations au
lieu de 257. Comme le modèle anglais, il s'appuie sur les majuscules : les
noms écrits en minuscules passent le plus souvent.

Sans le tag, ces packages sont simplement absents du build : rien à installer,
rien à configurer.

## Développement

```sh
go test ./...          # tests (TDD, corpus oracle)
golangci-lint run      # lint

# Comparaison avec le service Presidio officiel
docker run -d --name presidio-analyzer-e2e -p 127.0.0.1:5002:3000 \
    ghcr.io/data-privacy-stack/presidio-analyzer:2.2.366
go run ./internal/oracleharness -report docs/compatibility.md   # E2E span par span
go run ./internal/benchharness > docs/benchmark.md               # benchmark côte à côte
```

Statut : v1.0 — pipeline complet (analyzer, anonymizer,
46 recognizers génériques/US/UK/FR/DE/ES/IT, NER ONNX optionnel, harness E2E et
benchmark contre Presidio). Feuille de route : `docs/PLAN.md`, fiches par
feature : `docs/index/`.

## Licence

MIT — dérivé de l'architecture de Microsoft Presidio (MIT).
