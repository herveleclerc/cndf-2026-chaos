package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// --- CONFIGURATION ---
// Le namespace où se trouve ton application cible (ex: Google Microservices Demo)
const TargetNamespace = "shop"

// Le namespace où sont appliquées les règles Chaos Mesh (souvent le même que l'app)
const ChaosNamespace = "shop"

// --- VARIABLES GLOBALES (METRIQUES PROMETHEUS) ---

var (
	// Jauge pour les votes : Type GaugeVec pour permettre le .Set(0) (Nettoyage)
	votesGauge = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "game_votes_total",
			Help: "Nombre total de votes par option et par niveau",
		},
		[]string{"option", "level"},
	)

	// Jauge pour le niveau actuel : Pour affichage dans Grafana
	levelGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "game_level",
		Help: "Niveau actuel du jeu",
	})

	// Jauge pour le nombre de noeuds (Simulé pour le scénario)
	nodeCountGauge = prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "game_node_count",
		Help: "Nombre de noeuds actifs (Simulé)",
	})
)

// État du jeu en mémoire (Thread-safe)
var (
	gameLevel = 0 // 0 = Attente, 1, 2, 3
	mu        sync.RWMutex
)

func init() {
	// Enregistrement des métriques auprès de Prometheus
	prometheus.MustRegister(votesGauge, levelGauge, nodeCountGauge)

	// Valeur par défaut
	nodeCountGauge.Set(3)
}

func main() {
	// 1. Servir le Frontend statique (HTML/JS/CSS)
	// Le fichier index.html doit se trouver dans le dossier ./static/
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	// 2. Endpoint Prometheus (Scrapé par Grafana toutes les 5s)
	http.Handle("/metrics", promhttp.Handler())

	// 3. API : Recevoir un vote du public (depuis les téléphones)
	http.HandleFunc("/api/vote", handleVote)

	// 4. API : Le Frontend demande le niveau actuel (Polling JS)
	http.HandleFunc("/api/game-state", handleGameState)

	// 5. ADMIN : Changer le niveau (Déclenche le Reset auto des votes)
	http.HandleFunc("/api/admin/level", handleAdminLevel)

	// 6. ADMIN : Déclencher les actions (Init Symptôme, Fail, Fix)
	http.HandleFunc("/api/admin/trigger", handleTrigger)

	// 7. ADMIN : Bot pour remplir les votes (Test de charge / Démo)
	http.HandleFunc("/api/admin/populate", handleAdminPopulate)

	// 8. ADMIN : Reset manuel total (Nettoyage complet)
	http.HandleFunc("/api/admin/reset-votes", handleAdminResetVotes)

	fmt.Println("🎮 SRE Game Controller listening on :8080")
	fmt.Printf("🎯 Target Namespace: %s\n", TargetNamespace)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// --- HANDLERS HTTP ---

// handleVote : Enregistre le vote d'un participant
func handleVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	option := r.URL.Query().Get("option")
	level := r.URL.Query().Get("level")

	if option != "" {
		metricLabel := "level-" + level
		// Si le client n'envoie pas le niveau, on prend le niveau serveur courant
		if level == "" {
			mu.RLock()
			metricLabel = fmt.Sprintf("level-%d", gameLevel)
			mu.RUnlock()
		}
		// Incrémente la jauge pour l'option choisie
		votesGauge.WithLabelValues(option, metricLabel).Inc()
	}
	w.WriteHeader(http.StatusOK)
}

// handleGameState : Renvoie le niveau actuel au JS (Polling)
func handleGameState(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	defer mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{
		"level": gameLevel,
	})
}

// handleAdminLevel : Change le niveau ET nettoie les votes précédents
func handleAdminLevel(w http.ResponseWriter, r *http.Request) {
	setLevel := r.URL.Query().Get("set")
	if setLevel == "" {
		http.Error(w, "Missing 'set' parameter", http.StatusBadRequest)
		return
	}

	var newLevel int
	_, err := fmt.Sscanf(setLevel, "%d", &newLevel)
	if err != nil {
		http.Error(w, "Invalid level number", http.StatusBadRequest)
		return
	}

	mu.Lock()
	gameLevel = newLevel
	mu.Unlock()

	// 1. Mettre à jour la métrique du niveau pour Grafana
	levelGauge.Set(float64(newLevel))

	// 2. AUTO-RESET : On remet tous les votes à 0 pour nettoyer le graph immédiatement
	resetAllVotesInternal()

	log.Printf("🚨 ADMIN: Niveau changé à %d (Votes reset auto)", newLevel)
	fmt.Fprintf(w, "Level set to %d and votes reset.", newLevel)
}

// handleTrigger : Le cœur du jeu (Actions, Chaos, Réparations)
func handleTrigger(w http.ResponseWriter, r *http.Request) {
	action := r.URL.Query().Get("action")
	var cmd *exec.Cmd

	log.Printf("🔥 Trigger demandé : %s", action)

	switch action {

	// ==========================================
	// NIVEAU 1 : LATENCE (Frontend)
	// ==========================================

	case "l1_init": // 1. SYMPTÔME : Stress CPU (Charge)
		log.Println("⚠️ Level 1 Init: Stress CPU")
		cmd = exec.Command("kubectl", "apply", "-f", "/chaos/l1-init.yaml")

	case "l1_scale_fail": // A. ÉCHEC : Latence Réseau (Death Spiral)
		log.Println("❌ Fail: Latence réseau ajoutée et scale-up du frontend")
		// 1. On scale le frontend pour donner l'illusion que ça a un effet
		exec.Command("kubectl", "scale", "deployment/frontend", "--replicas=2", "-n", TargetNamespace).Run()
		// 2. On supprime le chaos CPU initial pour le remplacer
		exec.Command("kubectl", "delete", "stresschaos", "level1-symptom-cpu", "-n", ChaosNamespace).Run()
		// 3. On applique le nouveau chaos CPU plus agressif
		exec.Command("kubectl", "apply", "-f", "/chaos/l1-fail-cpu-override.yaml").Run()
		// 4. On applique le chaos de latence réseau
		cmd = exec.Command("kubectl", "apply", "-f", "/chaos/l1-fail.yaml")

	case "l1_cpu_risk": // B. RISQUE : Pod Kill Loop
		log.Println("⚠️ Risk: Pod Kill Loop")
		cmd = exec.Command("kubectl", "apply", "-f", "/chaos/l1-kill.yaml")

	case "l1_fix_restart": // C. SUCCÈS : Restart
		log.Println("✅ Fix: Restart Pods")
		// 1. On supprime tous les chaos possibles du niveau 1
		exec.Command("kubectl", "delete", "stresschaos", "level1-symptom-cpu", "-n", ChaosNamespace, "--ignore-not-found=true").Run()
		exec.Command("kubectl", "delete", "stresschaos", "level1-fail-cpu", "-n", ChaosNamespace, "--ignore-not-found=true").Run()
		exec.Command("kubectl", "delete", "networkchaos", "level1-fail-latency", "-n", ChaosNamespace, "--ignore-not-found=true").Run()

		// 2. On supprime les pods pour forcer un redmarrage frais
		cmd = exec.Command("kubectl", "delete", "pod", "-n", TargetNamespace, "-l", "app=frontend", "--wait=false")

	// ==========================================
	// NIVEAU 2 : SPLIT BRAIN (Catalog)
	// ==========================================

	case "l2_init": // 1. SYMPTÔME : 50% Packet Loss
		log.Println("⚠️ Level 2 Init: 50% Packet Loss")
		cmd = exec.Command("kubectl", "apply", "-f", "/chaos/l2-init.yaml")

	case "l2_flush_fail": // A. ÉCHEC : 100% Packet Loss
		log.Println("❌ Fail: 100% Packet Loss")
		cmd = exec.Command("kubectl", "apply", "-f", "/chaos/l2-fail.yaml")

	case "l2_fix_rollback": // B. SUCCÈS : Rollback
		log.Println("✅ Fix: Rollback Deployment")
		// On supprime le chaos réseau initial
		exec.Command("kubectl", "delete", "networkchaos", "level2-symptom-loss", "-n", ChaosNamespace).Run()
		cmd = exec.Command("kubectl", "rollout", "restart", "deployment/frontend", "-n", TargetNamespace)

	case "l2_allow_useless": // C. INUTILE (Placebo)
		log.Println("⚠️ Action placebo exécutée (Logs only)")
		fmt.Fprint(w, "Security Groups opened (Placebo action - No effect)")
		return

	// ==========================================
	// NIVEAU 3 : NODE FAILURE (Apocalypse)
	// ==========================================

	case "l3_init": // 1. SYMPTÔME : Scale 0 (Simule une panne de noeud)
		log.Println("💀 Level 3 Init: Simulation Node Down (Scale all deployments on frontend's node to 0)")

		// Simulation : on passe à 2 noeuds
		nodeCountGauge.Set(2)

		// Logique plus complexe : on ne peut pas utiliser une seule commande.
		// On va exécuter un petit script shell pour simuler la panne de noeud.
		script := `
			set -e
			# 1. Trouver le noeud du pod frontend
			FRONTEND_NODE=$(kubectl get pods -n %s -l app=frontend -o jsonpath='{.items[0].spec.nodeName}')
			if [ -z "$FRONTEND_NODE" ]; then
				echo "Erreur: Impossible de trouver le noeud du pod frontend." >&2
				exit 1
			fi
			echo "Frontend trouvé sur le noeud: $FRONTEND_NODE"

			# 2. Lister tous les pods sur ce noeud et trouver les déploiements parents uniques
			DEPLOYMENTS=$(kubectl get pods -n %s --field-selector=spec.nodeName=$FRONTEND_NODE -o jsonpath='{range .items[*]}{.metadata.ownerReferences[?(@.kind=="ReplicaSet")].name}{"\n"}{end}' | \
				xargs -I {} kubectl get rs -n %s {} -o jsonpath='{.metadata.ownerReferences[?(@.kind=="Deployment")].name}{"\n"}' | \
				sort -u)

			if [ -z "$DEPLOYMENTS" ]; then
				echo "Aucun déploiement trouvé sur le noeud $FRONTEND_NODE. Bizarre." >&2
				exit 0
			fi

			# 3. Scaler chaque déploiement à 0
			for DEPLOY in $DEPLOYMENTS; do
				echo "Scaling down deployment: $DEPLOY"
				kubectl scale deployment/$DEPLOY --replicas=0 -n %s
			done
		`
		// On injecte le namespace dans le script pour le rendre dynamique
		cmd = exec.Command("sh", "-c", fmt.Sprintf(script, TargetNamespace, TargetNamespace, TargetNamespace, TargetNamespace))

	case "l3_reboot_fail": // A. ÉCHEC : Panic Pod (Erreur visuelle)
		log.Println("⚠️ Fail: Tentative de redémarrage impossible")
		cmd = exec.Command("kubectl", "run", "panic-pod", "--image=k8s.gcr.io/pause:latest", "--restart=Never", "-n", TargetNamespace)

	case "l3_noop": // C. PLACEBO : Ne rien faire
		log.Println("⚠️ Action placebo exécutée (No-op)")
		fmt.Fprint(w, "Action 'No-op' executed. No changes made.")
		return
	case "l3_autoscale": // B. SUCCÈS : Scale up (Autoscaler)
		log.Println("✅ Fix: Node recovered, scaling all deployments up")

		nodeCountGauge.Set(3)

		// On remet tous les déploiements du namespace à 1, puis le frontend à 1
		script := `
			set -e
			# 1. Lister tous les déploiements dans le namespace de la boutique
			DEPLOYMENTS=$(kubectl get deployments -n %s -o jsonpath='{.items[*].metadata.name}')

			if [ -z "$DEPLOYMENTS" ]; then
				echo "Aucun déploiement trouvé dans le namespace %s." >&2
				exit 0
			fi

			# 2. Remettre la plupart des services à 1 réplica
			for DEPLOY in $DEPLOYMENTS; do
				if [ "$DEPLOY" != "frontend" ]; then
					echo "Scaling up deployment: $DEPLOY to 1 replica"
					kubectl scale deployment/$DEPLOY --replicas=1 -n %s
				fi
			done

			# 3. Simuler l'autoscaler pour le frontend qui monte à 1
			echo "Scaling up frontend deployment to 1 replicas"
			kubectl scale deployment/frontend --replicas=1 -n %s
		`
		cmd = exec.Command("sh", "-c", fmt.Sprintf(script, TargetNamespace, TargetNamespace, TargetNamespace, TargetNamespace))

	// ==========================================
	// GLOBAL : NETTOYAGE & URGENCE
	// ==========================================

	case "heal": // URGENCE : Tout réparer
		log.Println("🚑 HEAL: Suppression de tout le chaos et retour à la normale")

		// Heal nodes
		nodeCountGauge.Set(3)

		// 1. Supprime tous les objets Chaos Mesh
		cleanupCmd := exec.Command("kubectl", "delete", "--all", "schedule,networkchaos,podchaos,stresschaos", "-n", ChaosNamespace, "--ignore-not-found=true", "--wait=false")
		if output, err := cleanupCmd.CombinedOutput(); err != nil {
			log.Printf("Warning during chaos cleanup: %s", string(output))
		}

		// 2. Nettoyage du pod de panique (Niveau 3)
		exec.Command("kubectl", "delete", "pod", "panic-pod", "-n", TargetNamespace, "--ignore-not-found=true", "--wait=false").Run()

		// 3. On remet l'app à l'état stable (1 replica)
		cmd = exec.Command("kubectl", "scale", "deployment/frontend", "--replicas=1", "-n", TargetNamespace)

	default:
		http.Error(w, "Unknown action", http.StatusBadRequest)
		return
	}

	// Exécution de la commande
	if cmd != nil {
		out, err := cmd.CombinedOutput()
		if err != nil {
			log.Printf("❌ Error executing %s: %s | Output: %s", action, err, string(out))
			http.Error(w, fmt.Sprintf("Action failed: %s\nOutput: %s", err, out), 500)
			return
		}
		log.Printf("✅ Action Success: %s", action)
		fmt.Fprintf(w, "Action %s executed successfully.\nOutput: %s", action, string(out))
	}
}

// handleAdminPopulate : Ajoute des votes massivement (Bot)
func handleAdminPopulate(w http.ResponseWriter, r *http.Request) {
	amountStr := r.URL.Query().Get("amount")
	option := r.URL.Query().Get("option")
	level := r.URL.Query().Get("level")

	if amountStr == "" || option == "" || level == "" {
		http.Error(w, "Missing params", http.StatusBadRequest)
		return
	}

	var amount int
	fmt.Sscanf(amountStr, "%d", &amount)

	metricLabel := "level-" + level
	votesGauge.WithLabelValues(option, metricLabel).Add(float64(amount))

	msg := fmt.Sprintf("🤖 Bot: +%d votes pour %s (Niveau %s)", amount, option, level)
	log.Println(msg)
	fmt.Fprint(w, msg)
}

// handleAdminResetVotes : Reset manuel (via API)
func handleAdminResetVotes(w http.ResponseWriter, r *http.Request) {
	resetAllVotesInternal()

	// Reset aussi le niveau à 0
	mu.Lock()
	gameLevel = 0
	mu.Unlock()
	levelGauge.Set(0)
	nodeCountGauge.Set(3)

	log.Println("🧹 ADMIN: Reset total effectué.")
	fmt.Fprint(w, "All votes reset to 0.")
}

// resetAllVotesInternal : Fonction utilitaire pour forcer les compteurs à 0
func resetAllVotesInternal() {
	options := []string{"A", "B", "C"}
	levels := []string{"level-0", "level-1", "level-2", "level-3"}

	for _, lvl := range levels {
		for _, opt := range options {
			votesGauge.WithLabelValues(opt, lvl).Set(0)
		}
	}
}
