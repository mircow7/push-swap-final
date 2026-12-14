# push-swap

Projet Go composé de deux programmes :

- **`push-swap`** : reçoit une liste d'entiers (les `EventRecordID` d'un export de journal d'événements Windows) et affiche, sur la sortie standard, la plus courte liste d'instructions qu'il trouve pour la trier avec deux piles `a` et `b`.
- **`checker`** : reçoit la même liste en argument, lit des instructions sur l'entrée standard, les exécute et affiche `OK` si `a` est triée et `b` vide, `KO` sinon.

Seule la bibliothèque standard de Go est utilisée.

## Compilation et tests

```sh
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
go test ./...
```

Un `Makefile` est fourni (`make build`, `make test`, `make e2e`, `make clean`).
`make e2e` lance `scripts/e2e.sh`, qui vérifie les deux binaires de bout en bout (exemples du sujet, erreurs, listes aléatoires de 5, 10, 100 et 500 valeurs).

## Utilisation

```sh
$ ./push-swap "2 1 3 6 5 8"          # les arguments peuvent être entre guillemets...
$ ./push-swap 2 1 3 6 5 8            # ...ou séparés
$ ./push-swap "0 one 2 3"            # -> Error (sur stderr)
$ ./push-swap "48213 48209 48215 48209 48212"   # doublon -> Error
$ ./push-swap                        # aucun argument -> rien

$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | wc -l
$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
OK
$ echo -e "rra\npb\nsa\nrra\npa" | ./checker "3 2 1 0"
OK
```

Le premier entier est le sommet de la pile `a`. Le plus petit doit finir au sommet.

## Erreurs

`Error\n` est écrit sur la sortie d'erreur (code de sortie 1) si :

- un argument n'est pas un entier (ou ne tient pas dans un `int`) ;
- une valeur apparaît deux fois ;
- (checker) une instruction n'existe pas ou est mal écrite (casse, espaces).

Dans le contexte forensique du sujet, c'est ainsi qu'un export corrompu ou falsifié est rejeté.

## Organisation

```
push-swap/
├── cmd/
│   ├── checker/main.go        # point d'entrée du checker
│   └── push-swap/main.go      # point d'entrée de push-swap
├── internal/
│   ├── parser/                # validation des entrées (entiers, doublons, instructions)
│   ├── stack/                 # piles a et b, les 11 instructions
│   └── solver/                # algorithme de tri, génère les instructions
├── scripts/e2e.sh             # tests de bout en bout des binaires
├── Makefile
├── go.mod
└── README.md
```

## Algorithme

Le solveur travaille sur les **rangs** des valeurs (0 à n-1) : seul l'ordre relatif compte.

| Taille | Méthode |
|--------|---------|
| déjà trié, 0 ou 1 valeur | aucune instruction |
| 2 à 7 valeurs | **recherche exhaustive en largeur (BFS)** sur tous les états `(a, b)` atteignables : le programme obtenu est **prouvé le plus court** |
| 8 valeurs et plus | **algorithme glouton « coup le moins cher »** (voir ci-dessous) |

Algorithme glouton :

1. Pousser vers `b` jusqu'à ne laisser que 3 valeurs dans `a`. `b` est maintenu **décroissante** (de façon cyclique). À chaque étape, on évalue le coût de chaque élément de `a` (rotations nécessaires pour amener l'élément et sa case cible au sommet) et on joue le moins cher. Si les deux piles tournent dans le même sens, `rr` / `rrr` comptent pour une seule instruction.
2. Trier les 3 valeurs restantes de `a` (au plus 2 instructions).
3. Ramener les éléments de `b` vers `a`, toujours en choisissant le moins cher, `a` étant maintenue **croissante** (cyclique).
4. Faire tourner `a` (`ra` ou `rra`, le plus court) pour amener le minimum au sommet.

Résultats mesurés (valeurs aléatoires) :

| Valeurs | Instructions (moyenne) | Instructions (pire cas observé) |
|---------|------------------------|---------------------------------|
| 3 | ≈ 1 | 2 (optimal) |
| 5 | ≈ 5 | 8 (optimal) |
| 100 | ≈ 555 | ≈ 630 (< 700) |
| 500 | ≈ 5050 | ≈ 5400 (< 5500) |
