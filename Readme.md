# Système MapReduce Distribué avec Dashboard Web

Un système distribué de type MapReduce robuste implémenté en Go, avec un tableau de bord web en temps réel et support Docker pour une déploiement facile et collaboratif.

## 🚀 Caractéristiques

- **Architecture Distribuée** : Master-Worker pour traitement parallèle
- **Tolérance aux Pannes** : Détection et réattribution des tâches
- **Dashboard Web** : Moniteur en temps réel avec statistiques détaillées
- **Containerisation** : Support complet Docker et docker-compose
- **Logging Structuré** : Logs détaillés avec niveaux configurables
- **Health Checks** : Endpoints de santé pour monitoring
- **API RPC & REST** : Intégration facile avec d'autres systèmes
- **Tests Complets** : Suite de tests unitaires couvrant tous les modules

## 📋 Nouvelles Améliorations pour Collaboration

Fichiers ajoutés pour collaboration et qualité :

- **Makefile** : 15+ commandes de build, test, deploy
- **Dockerfile & docker-compose.yml** : Containerisation complète (master + 3 workers)
- **.gitignore** : Gestion Git excellente
- **mapreduce/logger.go** : Logging structuré avec 5 niveaux
- **mapreduce/config.go** : Configuration centralisée (défaut + env vars)
- **mapreduce/errors.go** : Gestion d'erreurs robuste avec codes prédéfinis
- **mapreduce/health.go** : Health checks et API REST
- **mapreduce/utils.go** : Utilitaires système (ID gen, retry, port check)

## 📖 Guide de Contribution Rapide

**Signaler un Bug:**

- Vérifiez que le bug n'existe pas déjà
- Fournissez: description, étapes reproduction, environnement
- Incluez logs/erreurs pertinents

**Proposer une Feature:**

- Décrivez le problème ou le besoin
- Expliquez votre solution proposée
- Discutez des cas d'usage et impact

**Pull Request:**

```bash
# 1. Fork et créer une branche
git checkout -b feature/ma-feature

# 2. Développer avec vérification
make fmt && make vet && make test

# 3. Committer avec format standard
git commit -m "feat: description courte"

# 4. Pousser et créer PR
git push origin feature/ma-feature
```

## 🛠️ Standards de Code

**Nommage:**

- Fonctions publiques: `PascalCase` (ex: `DoMap`)
- Fonctions privées: `camelCase` (ex: `doMapInternal`)
- Constantes: `UPPER_CASE` ou `PascalCase`

**Gestion des Erreurs:**

```go
if err != nil {
    Errorf("Operation failed: %v", err)
    return WrapError(ErrCodeFileIO, "Message", err)
}
```

**Logging:**

```go
Infof("Task started")          // Info
Debugf("Debug: %v", value)     // Debug
Warnf("Warning: %s", msg)      // Warning
Errorf("Error: %v", err)       // Error
```

**Tests:**

```go
func TestNomFonction_CasTest(t *testing.T) {
    // Arrange: Préparer les données
    // Act: Exécuter
    // Assert: Vérifier
}
```

## ⚙️ Configuration Complète

**Toutes les variables d'environnement:**

```bash
# Master
MASTER_PORT=1234              # Port RPC
HEARTBEAT_TIMEOUT=30s         # Timeout heartbeat
TASK_TIMEOUT=5m               # Timeout tâche
MAX_RETRIES=3                 # Tentatives
LOG_LEVEL=INFO                # DEBUG, INFO, WARN, ERROR
DASHBOARD_PORT=8080           # Port web

# Worker
WORKER_ID=worker-001          # ID (requis)
MAX_CONCURRENT_TASKS=4        # Tâches parallèles
```

**Charger depuis code:**

```go
cfg := mapreduce.LoadFromEnvironment()  // Depuis env vars
cfg := mapreduce.DefaultConfig()        // Défaut
cfg.Validate()                          // Valider
```

## 🔍 Debugging & Tests

**Activer debug:**

```bash
export LOG_LEVEL=DEBUG
./master.exe -job testjob -files input/input1.txt
```

**Vérifier santé:**

```bash
curl http://localhost:8080/api/health
```

**Tests local:**

```bash
make build && make test
make run-master  # Terminal 1
make run-worker  # Terminal 2+
cat mrtmp.testjob  # Voir résultats
```

## 📊 API REST Endpoints

```bash
GET /api/health      # {"status":"healthy","uptime":"...","workers_active":3}
GET /api/stats       # {"job_name":"testjob","map_tasks":{...},...}
GET /api/tasks       # {"tasks":[...],"total":10,"completed":7}
GET /api/workers     # {"workers":[...],"total":3,"active":2}
```

## ⚡ Démarrage Rapide

**Option 1 : Make (Recommandé)**

```bash
cd MapReduce-Distribue-main
make build          # Compiler
make run-master     # Terminal 1 - Master
```

Terminal 2:

```bash
make run-worker     # Worker
```

**Option 2 : Docker Compose**

```bash
docker-compose up -d
open http://localhost:8080
docker-compose down
```

**Option 3 : Manuel**

```bash
go build -o master ./cmd/master
go build -o worker ./cmd/worker
./master -job testjob -files input/input1.txt -nreduce 2
./worker -id worker1 -master localhost:1234
```

## 🎮 Commandes Make

```bash
make help           # Afficher les commandes disponibles
make build          # Compiler master et worker
make run-master     # Lancer le master
make run-worker     # Lancer un worker
make test           # Exécuter les tests
make coverage       # Générer un rapport de couverture
make clean          # Nettoyer les artefacts
make fmt            # Formater le code
make lint           # Vérifier le code (fmt + vet)
make docker-build   # Construire l'image Docker
make docker-up      # Lancer les services Docker
make docker-down    # Arrêter les services Docker
make deps           # Télécharger les dépendances
make all            # Tout faire (clean, deps, lint, build, test)
```

## 🌐 Interfaces d'Accès

### Dashboard Web

- **URL** : http://localhost:8080
- Affiche : Progression, tâches, workers, statistiques en temps réel

### Endpoints API REST

```bash
GET /api/health      # Vérification de santé du système
GET /api/stats       # Statistiques détaillées
GET /api/tasks       # Liste des tâches et leur état
GET /api/workers     # Disponibilité et statut des workers
```

## 🔧 Configuration via Variables d'Environnement

```bash
# Master
export MASTER_PORT=1234              # Port RPC
export MASTER_ADDR=localhost:1234    # Adresse du master
export LOG_LEVEL=INFO                # DEBUG, INFO, WARN, ERROR
export DASHBOARD_PORT=8080           # Port du dashboard web

# Worker
export WORKER_ID=worker-001          # Identifiant unique
export MAX_CONCURRENT_TASKS=4        # Tâches parallèles
```

## 🧪 Tests

```bash
# Exécuter tous les tests
make test

# Exécuter un test spécifique
go test -v -run TestDoMap ./tests

# Rapport de couverture
make coverage
```

## 🐳 Docker

```bash
# Lancer tous les services
make docker-up

# Voir les logs
docker-compose logs -f master
docker-compose logs -f worker1

# Arrêter
make docker-down
```

## 📚 Support & Documentation

- **Makefile** : `make help` pour toutes les commandes
- **Code comments** : Tous les fichiers publics sont commentés
- **This README** : Documentation complète intégrée
- **Examples** : Voir les ficiers dans `tests/` et `input/`
- **GitHub Issues** : Pour questions et suggestions

Besoin d'aide? Consultez:

- Logs avec `export LOG_LEVEL=DEBUG`
- Documentation de code avec `grep -r "//"`
- Tests dans `tests/`
- Exemples dans `input/` et `web/`

## � Troubleshooting Avancé

### Problème : Le master ne démarre pas

**Symptômes:**

```bash
Error: Address already in use
Error: Permission denied
```

**Solutions:**

```bash
# 1. Vérifier le port
netstat -an | grep 1234

# 2. Tuer le processus existant
# Windows:
taskkill /PID [PID] /F
# Linux/Mac:
kill -9 [PID]

# 3. Changer le port
export MASTER_PORT=1235
./master -job testjob -files input/input1.txt -nreduce 2
```

### Problème : Les workers ne se connectent pas au master

**Diagnostique:**

```bash
# 1. Vérifier la connectivité
ping localhost
netstat -an | grep 1234

# 2. Logs du worker
export LOG_LEVEL=DEBUG
./worker -id worker1 -master localhost:1234

# 3. Vérifier le firewall
# Windows Firewall: Autoriser le port 1234
# Linux: sudo ufw allow 1234
```

### Problème : Les tâches ne se complètent pas

**Vérifications:**

```bash
# 1. Health check
curl http://localhost:8080/api/health

# 2. Voir les statistiques
curl http://localhost:8080/api/stats

# 3. Lister les tâches
curl http://localhost:8080/api/tasks

# 4. Vérifier les fichiers d'entrée
ls -la input/
file input/input1.txt
```

### Problème : Docker build échoue

**Solutions:**

```bash
# 1. Nettoyer les images
docker system prune -a

# 2. Rebuild avec cache désactivé
docker build --no-cache -t mapreduce:latest .

# 3. Vérifier les permissions
sudo usermod -aG docker $USER

# 4. Logs complets
docker build -t mapreduce:latest . --progress=plain
```

### Problème : Les résultats ne s'affichent pas

**Vérifications:**

```bash
# 1. Fichier de résultat
ls -la mrtmp.*

# 2. Contenu du fichier
cat mrtmp.testjob

# 3. Permissions
chmod 644 mrtmp.*

# 4. Chemin complet
pwd
find . -name "mrtmp.*"
```

### Conseils de Debugging Général

```bash
# Activer les logs de debug
export LOG_LEVEL=DEBUG

# Tracer les appels RPC
tcpdump -i lo port 1234       # Linux
netsh trace start              # Windows

# Profiler la performance
./master -job testjob -files input/input3large.txt -nreduce 4

# Vérifier la mémoire
top                           # Linux
Get-Process | Sort -Descending -Property WorkingSet | Select -First 5  # Windows
```

## �👥 Contributeurs

Ce projet est développé par une équipe talentueuse:

| Contributeur           | Rôle                    | GitHub                                           |
| ---------------------- | ----------------------- | ------------------------------------------------ |
| Amine Trabelsi         | Project Admin & DevOps  | [@TrabelsiAmin](https://github.com/TrabelsiAmin) |
| Aymen Jeddou           | Core Developer          | -                                                |
| Abderrahim Neji        | Contributor & Requester | -                                                |
| Mohamed Amine Trabelsi | Team Member             | -                                                |

### Comme Contribuer

Nous accueillons les contributions de qualité! Voici le processus:

1. **Fork ou Cloner** le repository

   ```bash
   git clone https://github.com/TrabelsiAmin/MapReduce-Distribue.git
   ```

2. **Créer une branche feature**

   ```bash
   git checkout -b feat/your-feature  # Nouvelle feature
   git checkout -b fix/your-bug       # Correction
   git checkout -b docs/improvements  # Documentation
   ```

3. **Faire vos changements et tester**

   ```bash
   make fmt          # Formater le code
   make vet          # Vérifier les erreurs
   make test         # Exécuter les tests
   ```

4. **Committer avec message clair**

   ```bash
   git commit -m "feat: Add cool feature"
   # Types disponibles: feat, fix, docs, test, refactor, perf
   ```

5. **Pousser et créer une Pull Request**
   ```bash
   git push origin feat/your-feature
   ```
   Puis sur GitHub: cliquez **"Compare & pull request"**

### ✅ Checklist avant PR

- [ ] Tests passent : `make test`
- [ ] Code formaté : `make fmt`
- [ ] Pas de warnings : `make vet`
- [ ] Commit message clair et spécifique
- [ ] Documentation mise à jour (si nécessaire)
- [ ] Pas de dépendances inutiles

### 👥 Notre Équipe

| Contributeur               | Rôle           | Status           | Lien                                             |
| -------------------------- | -------------- | ---------------- | ------------------------------------------------ |
| **Amine Trabelsi**         | Administrateur | 🔴 Actif         | [@TrabelsiAmin](https://github.com/TrabelsiAmin) |
| **Abderrahim Neji**        | Développeur    | 🟢 Collaborateur | abderrahim.neji@fsb.ucar.tn                      |
| **Aymen Jeddou**           | Développeur    | 🔵 Invité        | -                                                |
| **Mohamed Amine Trabelsi** | Membre         | 🔵 Invité        | -                                                |

### 💬 Support & Communication

- **Issues** : pour les bugs et demandes de features
- **Pull Requests** : pour contribuer du code
- **Discussions** : pour les questions et idées

Nous accueillons toutes les contributions! 🎉

---

**Version** : 1.0.0  
**Dernière mise à jour** : 14 février 2026

Pour démarrer rapidement, exécutez :

```bash
make build && make run-master
```
