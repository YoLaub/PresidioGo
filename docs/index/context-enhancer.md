---
id: okf-005
feature: context-enhancer
branch: feature/context-enhancer
status: done
files:
  - contextaware/enhancer.go (Enhancer, défauts du fork 0.35/0.4/5-avant/0-après)
  - contextaware/tokenize.go, stopwords.go (spaCy-like tokens, spaCy stop words de/en/es/fr/it)
  - recognizer/pattern_recognizer.go (WithContextWords, ContextWords())
  - recognizers/generic/*.go (mots de contexte CONTEXT du fork ajoutés aux 7)
tests:
  - contextaware/enhancer_test.go (7 tests : boost, fenêtre, min, plafond)
  - contextaware/context_truth_test.go: 38/38 English texts vs Presidio (scripts/gen_en_context_truth.py)
  - recognizers/de/context_test.go: 30/31 German texts (Lieferadresse lemma pinned)
  - recognizers/es/context_test.go: 16/16; recognizers/it/context_test.go: 17/19 (patenti, passaporti lemmas pinned)
decisions:
  - "2026-07-16 : matching « substring » sur la fenêtre jointe en minuscules (mode du fork) — sans lemmatisation tant que le NLP n'est pas branché"
  - "2026-07-16 : recognizer d'origine retrouvé via Explanation.Recognizer ; interface ContextAware par assertion de type"
  - "2026-12-03: window = Presidio's keyword walk: from the entity's first token, prefix+1 keywords back, skipping spaCy stop words, ':' tokens and 'be'; substring match per token (multi-word context words never match, as in Presidio)"
  - "2026-12-03: stop list chosen by the recognizer's Language(); no list for other languages"
  - "2026-12-03: tokens approximate spaCy per language (hyphen, '/', ':', apostrophes), probed in the image; bench +4% on one core (noise level)"
  - "2026-07-16 : mots de contexte injectés par script Python (7 fichiers d'un coup, assertions de comptage)"
---

**Quoi** : boost contextuel — si un mot de contexte du recognizer apparaît dans
les 5 mots précédant l'entité, score +0.35 (min 0.4, plafonné à 1.0),
ContextBoost tracé dans l'Explanation.

**Pièges** :
- Le matching substring boostera « ip » dans « description » : fidèle au fork,
  à revisiter quand la lemmatisation NLP sera branchée.
