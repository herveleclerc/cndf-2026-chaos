const outputContent = document.getElementById('output-content');
const currentLevelSpan = document.getElementById('current-level');

// L'API est maintenant sur le même domaine, on peut utiliser un chemin relatif.
const API_BASE_URL = "/api/admin";

const actions = {
    // Level 1
    '1a': 'l1_scale_fail',
    '1b': 'l1_cpu_risk',
    '1c': 'l1_fix_restart',
    // Level 2
    '2a': 'l2_flush_fail',
    '2b': 'l2_fix_rollback',
    '2c': 'l2_allow_useless',
    // Level 3
    '3a': 'l3_reboot_fail',
    '3b': 'l3_autoscale',
    // 3c ne fait rien, il affiche juste un message.
    '3c': null,
};

const actionMessages = {
    '1a': "Trafic s'effondre. Latence = 2s.\nMauvaise idée ! Vous saturez la base de données (Death Spiral).",
    '1b': "Pods clignotent rouge/vert.\nRisqué ! Les pods redémarrent en boucle (Kill Loop).",
    '1c': "Les Pods disparaissent et reviennent verts.\nLa solution brutale mais efficace (Memory Flush).",
    '2a': "Erreur 500 permanente. Trafic à 0.\nCatastrophe ! Vous avez coupé tout le réseau.",
    '2b': "Tout redevient vert immédiatement.\nBravo ! Retour à la version stable.",
    '2c': "Rien ne change (ça bug encore).\nC'est un placebo. Ça ne répare rien (Bug applicatif).",
    '3a': "Un pod rouge (Error) apparaît. Site toujours down.\nPanique inutile. Le nœud est physiquement mort.",
    '3b': "Les pods remontent. Site UP.",
    '3c': "Vous pouvez attendre longtemps !!!!!!!!!!!!",
};

function showOutput(message) {
    outputContent.textContent = message;
}

function runLevel(level) {
    showOutput(`Lancement du niveau ${level}...`);

    fetch(`${API_BASE_URL}/level?set=${level}`)
        .then(response => {
            if (!response.ok) throw new Error(`Erreur lors du réglage du niveau: ${response.statusText}`);
            return response.text();
        })
        .then(() => {
            showOutput(`Niveau ${level} réglé. Initialisation...`);
            return fetch(`${API_BASE_URL}/trigger?action=l${level}_init`);
        })
        .then(response => {
            if (!response.ok) throw new Error(`Erreur lors de l'initialisation du niveau: ${response.statusText}`);
            return response.text();
        })
        .then(data => {
            showOutput(`Niveau ${level} lancé avec succès.\n\nRéponse du serveur:\n${data}`);
            currentLevelSpan.textContent = level;
        })
        .catch(error => {
            console.error('Erreur:', error);
            showOutput(`Erreur lors du lancement du niveau ${level}: ${error.message}`);
        });
}

function runAction(actionName) {
    if (actionName === 'clean') {
        clean();
        return;
    }

    // Cas spécial pour 3c
    if (actionName === '3c') {
        showOutput(actionMessages['3c']);
        return;
    }

    const trigger = actions[actionName];
    if (!trigger) {
        showOutput(`Action inconnue: ${actionName}`);
        return;
    }

    showOutput(`Lancement de l'action: ${actionName} (${trigger})...`);

    fetch(`${API_BASE_URL}/trigger?action=${trigger}`)
        .then(response => {
            if (!response.ok) throw new Error(`Erreur lors de l'exécution de l'action: ${response.statusText}`);
            return response.text();
        })
        .then(data => {
            let fullMessage = `Action ${actionName} exécutée avec succès.\n\n--- Réponse du serveur ---\n${data}`;
            
            const audienceMessage = actionMessages[actionName];
            if (audienceMessage) {
                fullMessage += `\n\n--- Message pour l'audience ---\n${audienceMessage}`;
            }

            showOutput(fullMessage);
        })
        .catch(error => {
            console.error('Erreur:', error);
            showOutput(`Erreur lors de l'exécution de l'action ${actionName}: ${error.message}`);
        });
}

function clean() {
    showOutput('Nettoyage du jeu...');

    fetch(`${API_BASE_URL}/trigger?action=heal`)
        .then(response => {
            if (!response.ok) throw new Error(`Erreur lors de la guérison: ${response.statusText}`);
            return response.text();
        })
        .then(() => {
            showOutput('Environnement guéri. Réinitialisation des votes...');
            return fetch(`${API_BASE_URL}/reset-votes`);
        })
        .then(response => {
            if (!response.ok) throw new Error(`Erreur lors de la réinitialisation des votes: ${response.statusText}`);
            return response.text();
        })
        .then(data => {
            showOutput(`Nettoyage réussi.\n\nRéponse du serveur:\n${data}`);
            currentLevelSpan.textContent = "N/A";
        })
        .catch(error => {
            console.error('Erreur:', error);
            showOutput(`Erreur lors du nettoyage: ${error.message}`);
        });
}
