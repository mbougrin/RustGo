# Go + Rust Integration Project

This project demonstrates how to build and run a Go program that calls a Rust module using FFI (Foreign Function Interface).

## 🗂️ Project Structure

- `run.sh` – Runs the Go program (which calls Rust code)
- `clean.sh` – Cleans all generated binaries and build artifacts
- `build.sh` – Builds both the Go and Rust parts of the project

## 🚀 Usage

### 1. Build the project

```bash
./build.sh

# Test Scripts for Go + Rust Backend

Ce projet contient des scripts shell permettant de tester les principaux endpoints API du service backend développé en Go (API) et Rust (logique métier).

## 🗂️ Structure du projet

- `test_ingest.sh` — Teste l’ingestion de données JSON/CSV via un POST sur `/ingest`
- `test_get_ingest.sh` — Récupère les données ingérées via un GET sur `/rides`
- `test_balances.sh` — Interroge le calcul des soldes chauffeurs via un GET sur `/balances`

## 🚀 Utilisation

Assurez-vous que le serveur backend est démarré et écoute sur `http://localhost:8080` avant d’exécuter les scripts.

### 1. Tester l’ingestion des données

```bash
./test_ingest.sh

Contexte & Contraintes Techniques

    Rust : utilisé pour la logique métier et les calculs, implémenté en bibliothèque Rust exposée via FFI.

    Go : expose une API HTTP (REST) pour orchestrer l’ingestion (POST /ingest) et appeler les fonctions Rust pour les calculs.

    Interopérabilité Go↔Rust : réalisée via FFI (Foreign Function Interface) pour des performances optimales et gestion directe des types.

    Tests unitaires : présents côté Rust (calculs, parsing) et Go (endpoints API).

    Architecture : modulaire, avec séparation claire entre ingestion, calcul métier, et exposition HTTP.

    Démarrage simplifié : via scripts Makefile et shell (build.sh, run.sh), avec instructions détaillées.

Livrables

    Code complet Go + Rust, avec structure modulaire et commentaires clairs.

    Fichiers d’exemple JSON et CSV pour tester l’ingestion et le calcul.

    Documentation détaillée expliquant :

        L’architecture technique

        Les choix d’implémentation (interopérabilité FFI, stockage en mémoire)

        Les hypothèses de calcul (ex. calcul du solde net)

        La procédure de build, test, et déploiement

Évaluation

    Clarté & Qualité du code : code lisible, bien structuré, et commenté des deux côtés (Go & Rust).

    Tests : couverture pertinente assurant la fiabilité des calculs et endpoints.

    Interopérabilité : gestion fine des types et erreurs entre Go et Rust via FFI, assurant performance et robustesse.

    Déploiement : procédure simple, scripts de build & run automatisés, facilité d’usage.
