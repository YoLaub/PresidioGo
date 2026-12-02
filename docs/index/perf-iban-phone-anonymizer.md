---
id: okf-023
feature: perf-iban-phone-anonymizer
branch: codex/perf-pii-pipeline
status: done
files:
  - recognizers/generic/iban.go
  - internal/phonematch/phonematch.go
  - recognizers/generic/phone.go
  - anonymizer/engine.go
tests:
  - "Corpus de référence : 368 cas de téléphones et 342 cas IBAN"
  - "Comparaison avant/après sur 819 entrées des corpus oracle, Unicode, téléphones et IBAN, explications et texte anonymisé inclus"
decisions:
  - "Téléphones : partager les positions des candidats, conserver le budget et le curseur de chaque région et produire les explications après dédoublonnage"
  - "Anonymisation : conserver une copie des spans avant tout appel à un opérateur personnalisé"
---

Mesures locales sur Apple M5, médianes de trois passages alternés par version, par rapport à `32a25ab`.

| Parcours | GOMAXPROCS | Avant | Après |
|---|---:|---:|---:|
| Registre complet, document de 26,5 ko | 1 | 127,1 ms | 101,1 ms |
| Registre complet, même document | 10 | 30,5 ms | 28,3 ms |
| Téléphones, document varié, huit régions | 1 | 23,9 ms | 15,4 ms |
| Téléphones, même document | 10 | 6,53 ms | 5,84 ms |
| Validation IBAN compact | 1 | 1,55 µs et 6 688 o | 0,36 µs et 0 o |
| Anonymisation de 1 000 spans disjoints et triés | 1 | 344 µs | 48 µs |

Pour reproduire les parcours, lancer `go test -p 1 ./analyzer ./recognizers/generic ./anonymizer -run '^$' -bench 'RegistryComplet|PhoneRegions|IbanScore|AnonymizeDisjoint' -benchmem` avec `GOMAXPROCS=1` puis `GOMAXPROCS=10`.
