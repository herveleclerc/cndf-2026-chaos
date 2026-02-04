# 🎮 Chaos Engineering Game - Déroulé de Présentation

## CNDF 2026 - Session Interactive

---

## 🎤 Le Pitch (00:00 - 03:00)

### Qui suis-je ?

**[00:00 - 00:30]** Rapide présentation personnelle et contexte.

### Le Concept

**[00:30 - 01:30]**
> "Le Chaos Engineering, ce n'est pas casser des choses au hasard. C'est l'art de découvrir les faiblesses avant la catastrophe."

- Explication du Chaos Engineering
- Pourquoi c'est crucial en production
- Les principes de base

### Le Scénario

**[01:30 - 03:00]**
> "Vous êtes l'équipe SRE de garde. Votre cluster est pris en otage. Je suis vos mains, vous êtes le cerveau."

- Présentation du jeu interactif
- Explication du système de vote (A, B, C)
- Montrer le dashboard Grafana
- URL du jeu : `https://my.chaos.leclerc.biz`

**🔧 Actions techniques :**

```bash
# Préparation initiale (avant la présentation)
kubectl label node aks-main-25894572-vmss000000 role=admin
kubectl label nodes aks-main-25894572-vmss000001 role=shop
kubectl label nodes aks-main-25894572-vmss000002 role=shop

# Warm-up (s'assurer que tout est propre)
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
curl "https://my.chaos.leclerc.biz/api/admin/reset-votes"
```

---

## 🔥 NIVEAU 1 : LATENCE - "Slow Burn" (03:00 - 13:00)

### Introduction du Problème (03:00 - 04:00)

**[03:00 - 03:30]** Mise en contexte

- "Il est 3h du matin. Votre téléphone sonne."
- "Les clients se plaignent : le site est lent."
- "Vous ouvrez Grafana..."

**[03:30 - 04:00]** Activation du niveau

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=1"
```

### Déclenchement du Chaos (04:00 - 05:00)

**[04:00 - 04:30]** Lancement du symptôme

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_init"
```

**[04:30 - 05:00]** Observation

- "Regardez le dashboard : le CPU monte !"
- "La latence augmente progressivement..."
- "Les utilisateurs commencent à abandonner leurs paniers"

### Analyse et Vote (05:00 - 08:00)

**[05:00 - 06:30]** Présentation des options

#### 📊 **PROBLÈME OBSERVÉ :**

- CPU : 80-90%
- Latence : 500-800ms
- Trafic : en baisse
- Pods : stables mais surchargés

#### 🤔 **VOS OPTIONS :**

**Option A : Scale-Out (Augmenter le nombre de pods)**

- Logique : "Plus de pods = plus de capacité"
- Risque : Saturation de la base de données

**Option B : Vertical Scale (Augmenter les ressources CPU/RAM)**

- Logique : "Plus de puissance par pod"
- Risque : Redémarrage des pods

**Option C : Restart (Redémarrer les pods)**

- Logique : "Nettoyer la mémoire"
- Risque : Interruption de service brève

**[06:30 - 08:00]** Temps de vote et discussion

- Ouvrir le vote sur le dashboard
- Laisser l'audience débattre
- Montrer les votes en temps réel

### Verdict et Exécution (08:00 - 11:00)

#### Si OPTION A gagne (Scale-Out) ❌

**[08:00 - 08:30]** Annonce
> "La majorité a voté A : Scale-Out. Voyons ce qui se passe..."

**[08:30 - 09:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_scale_fail"
```

**[09:00 - 10:00]** Analyse de l'échec

- **Effet observé :** Trafic s'effondre, latence monte à 2s
- **Explication :** "Death Spiral ! Vous avez saturé la base de données."
- "Chaque nouveau pod crée plus de connexions DB"
- "La DB devient le goulot d'étranglement"
- "C'est l'effet inverse recherché !"

**[10:00 - 11:00]** Réparation

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

#### Si OPTION B gagne (Vertical Scale) ⚠️

**[08:00 - 08:30]** Annonce
> "Vous avez choisi B : Vertical Scale. C'est risqué..."

**[08:30 - 09:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_cpu_risk"
```

**[09:00 - 10:00]** Analyse du risque

- **Effet observé :** Pods clignotent rouge/vert (CrashLoopBackOff)
- **Explication :** "Kill Loop ! Les pods redémarrent en boucle."
- "Kubernetes tue les pods pour appliquer les nouvelles ressources"
- "Mais ils ne redémarrent pas proprement"
- "Vous avez créé une instabilité"

**[10:00 - 11:00]** Réparation

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

#### Si OPTION C gagne (Restart) ✅

**[08:00 - 08:30]** Annonce
> "Vous avez choisi C : Restart. La solution brutale mais efficace !"

**[08:30 - 09:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_fix_restart"
```

**[09:00 - 10:00]** Analyse du succès

- **Effet observé :** Pods disparaissent brièvement puis reviennent verts
- **Explication :** "Memory Flush ! Vous avez nettoyé les fuites mémoire."
- "Le problème était une fuite mémoire progressive"
- "Le restart a libéré les ressources"
- "C'est la solution la plus simple et efficace"

**[10:00 - 11:00]** Pas de réparation nécessaire (déjà résolu)

---

### Débriefing Niveau 1 (11:00 - 13:00)

**[11:00 - 12:00]** Leçons apprises

- **La bonne réponse :** Option C (Restart)
- **Pourquoi :** Fuite mémoire = restart nécessaire
- **Erreur commune :** Scaler sans comprendre la cause racine

**[12:00 - 13:00]** Transition

- "Bravo, vous avez survécu au premier niveau !"
- "Mais la nuit n'est pas terminée..."
- "Le téléphone sonne à nouveau..."

---

## 🧠 NIVEAU 2 : SPLIT BRAIN - "Erreurs 500" (13:00 - 23:00)

### Introduction du Problème (13:00 - 14:00)

**[13:00 - 13:30]** Mise en contexte

- "30 minutes plus tard..."
- "Les erreurs 500 explosent"
- "Mais seulement de manière intermittente"

**[13:30 - 14:00]** Activation du niveau

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=2"
```

### Déclenchement du Chaos (14:00 - 15:00)

**[14:00 - 14:30]** Lancement du symptôme

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_init"
```

**[14:30 - 15:00]** Observation

- "Regardez : 50% des requêtes échouent"
- "Mais l'autre moitié fonctionne parfaitement"
- "C'est un comportement bizarre..."

### Analyse et Vote (15:00 - 18:00)

**[15:00 - 16:30]** Présentation des options

#### 📊 **PROBLÈME OBSERVÉ :**

- Erreurs 500 : ~50% des requêtes
- Pods : tous verts (apparemment sains)
- Logs : erreurs de connexion intermittentes
- Pattern : aléatoire, pas de corrélation temporelle

#### 🤔 **VOS OPTIONS :**

**Option A : Flush IP Tables (Nettoyer les règles réseau)**

- Logique : "Problème réseau = reset réseau"
- Risque : Couper toute la connectivité

**Option B : Rollback (Retour à la version précédente)**

- Logique : "Bug applicatif dans le nouveau déploiement"
- Risque : Perte des nouvelles fonctionnalités

**Option C : Allow All (Ouvrir tous les Network Policies)**

- Logique : "Les Network Policies bloquent le trafic"
- Risque : Faille de sécurité

**[16:30 - 18:00]** Temps de vote et discussion

- Ouvrir le vote
- Encourager le débat
- "Pensez au pattern des erreurs..."

### Verdict et Exécution (18:00 - 21:00)

#### Si OPTION A gagne (Flush IP) ❌

**[18:00 - 18:30]** Annonce
> "Vous avez voté A : Flush IP Tables. Attention..."

**[18:30 - 19:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_flush_fail"
```

**[19:00 - 20:00]** Analyse de l'échec

- **Effet observé :** Erreur 500 permanente, trafic à 0
- **Explication :** "Catastrophe ! Vous avez coupé tout le réseau."
- "Flush IP a supprimé TOUTES les règles"
- "Y compris celles qui permettaient le trafic légitime"
- "Le site est maintenant complètement down"

**[20:00 - 21:00]** Réparation

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

#### Si OPTION B gagne (Rollback) ✅

**[18:00 - 18:30]** Annonce
> "Vous avez choisi B : Rollback. Voyons si c'est la bonne décision..."

**[18:30 - 19:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_fix_rollback"
```

**[19:00 - 20:00]** Analyse du succès

- **Effet observé :** Tout redevient vert immédiatement
- **Explication :** "Bravo ! Retour à la version stable."
- "Le nouveau déploiement avait un bug de compatibilité"
- "Certains pods utilisaient l'ancienne API, d'autres la nouvelle"
- "C'est un cas classique de 'Split Brain' applicatif"

**[20:00 - 21:00]** Pas de réparation nécessaire

---

#### Si OPTION C gagne (Allow All) ❌

**[18:00 - 18:30]** Annonce
> "Vous avez voté C : Allow All. Intéressant..."

**[18:30 - 19:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_allow_useless"
```

**[19:00 - 20:00]** Analyse de l'échec

- **Effet observé :** Rien ne change, ça bug encore
- **Explication :** "C'est un placebo. Ça ne répare rien."
- "Le problème n'était PAS les Network Policies"
- "C'était un bug applicatif dans le code"
- "Vous avez juste créé une faille de sécurité pour rien"

**[20:00 - 21:00]** Réparation

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

### Débriefing Niveau 2 (21:00 - 23:00)

**[21:00 - 22:00]** Leçons apprises

- **La bonne réponse :** Option B (Rollback)
- **Pourquoi :** Bug applicatif dans le nouveau déploiement
- **Erreur commune :** Chercher un problème réseau quand c'est applicatif

**[22:00 - 23:00]** Transition

- "Deux niveaux de passés !"
- "Mais le pire reste à venir..."
- "Le téléphone sonne encore..."

---

## 💀 NIVEAU 3 : NODE FAILURE - "Site Down" (23:00 - 33:00)

### Introduction du Problème (23:00 - 24:00)

**[23:00 - 23:30]** Mise en contexte

- "5h du matin. Vous n'avez pas dormi."
- "Alerte critique : SITE DOWN"
- "Tous les pods shop sont à 0"

**[23:30 - 24:00]** Activation du niveau

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=3"
```

### Déclenchement du Chaos (24:00 - 25:00)

**[24:00 - 24:30]** Lancement du symptôme

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_init"
```

**[24:30 - 25:00]** Observation

- "Le site est inaccessible"
- "Pods shop : 0/5"
- "Un nœud est marqué NotReady"
- "C'est le pire scénario..."

### Analyse et Vote (25:00 - 28:00)

**[25:00 - 26:30]** Présentation des options

#### 📊 **PROBLÈME OBSERVÉ :**

- Site : DOWN (HTTP 503)
- Pods shop : 0/5 (tous sur le nœud mort)
- Node status : NotReady
- Événements : "Node unreachable"

#### 🤔 **VOS OPTIONS :**

**Option A : Force Reboot (Redémarrer le nœud de force)**

- Logique : "Rebooter pour relancer les pods"
- Risque : Le nœud est peut-être physiquement mort

**Option B : New Node (Provisionner un nouveau nœud)**

- Logique : "Remplacer le nœud défaillant"
- Risque : Temps de provisionnement

**[26:30 - 28:00]** Temps de vote

- "C'est le moment crucial"
- "Votre décision impacte directement le RTO"
- "Votez !"

### Verdict et Exécution (28:00 - 31:00)

#### Si OPTION A gagne (Force Reboot) ❌

**[28:00 - 28:30]** Annonce
> "Vous avez choisi A : Force Reboot. Voyons..."

**[28:30 - 29:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_reboot_fail"
```

**[29:00 - 30:00]** Analyse de l'échec

- **Effet observé :** Un pod rouge (Error) apparaît, site toujours down
- **Explication :** "Panique inutile. Le nœud est physiquement mort."
- "Vous ne pouvez pas rebooter un serveur en panne matérielle"
- "Vous avez perdu du temps précieux"
- "Le site est toujours inaccessible"

**[30:00 - 31:00]** Réparation (provisionnement forcé)

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

#### Si OPTION B gagne (New Node) ✅

**[28:00 - 28:30]** Annonce
> "Vous avez choisi B : New Node. La voie du Cloud Native !"

**[28:30 - 29:00]** Exécution

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_autoscale"
```

**[29:00 - 30:00]** Analyse du succès

- **Effet observé :** Les pods remontent à 5, site UP
- **Explication :** "Autoscaler activé ! Kubernetes fait son travail."
- "Un nouveau nœud est provisionné automatiquement"
- "Les pods sont reschedulés sur le nouveau nœud"
- "C'est la philosophie Cloud Native : cattle, not pets"

**[30:00 - 31:00]** Observation de la récupération

- "Regardez les pods revenir un par un"
- "Le site est de nouveau accessible"
- "RTO : ~2 minutes"

---

### Débriefing Niveau 3 (31:00 - 33:00)

**[31:00 - 32:00]** Leçons apprises

- **La bonne réponse :** Option B (New Node)
- **Pourquoi :** Infrastructure as Cattle, pas Pets
- **Erreur commune :** S'accrocher à un nœud défaillant

**[32:00 - 33:00]** Transition vers la conclusion

- "Vous avez survécu à la nuit !"
- "Trois incidents majeurs gérés"
- "Voyons ce que vous avez appris..."

---

## 🏁 CONCLUSION (33:00 - 40:00)

### Récapitulatif (33:00 - 36:00)

**[33:00 - 34:00]** Les trois niveaux

| Niveau | Problème | Bonne Solution | Leçon Clé |
|--------|----------|----------------|-----------|
| **1. Latence** | Fuite mémoire | Restart | Comprendre la cause racine avant de scaler |
| **2. Split Brain** | Bug applicatif | Rollback | Différencier problème réseau vs applicatif |
| **3. Node Failure** | Nœud mort | New Node | Infrastructure as Cattle, not Pets |

**[34:00 - 36:00]** Principes du Chaos Engineering

1. **Hypothèse** : Formuler une hypothèse sur le comportement du système
2. **Expérimentation** : Injecter du chaos de manière contrôlée
3. **Observation** : Mesurer l'impact réel
4. **Apprentissage** : Améliorer la résilience

### Takeaways (36:00 - 38:00)

**[36:00 - 37:00]** Ce qu'il faut retenir

- ✅ Tester en production (de manière contrôlée)
- ✅ Avoir des runbooks pour chaque scénario
- ✅ Observer avant d'agir
- ✅ Automatiser la récupération

**[37:00 - 38:00]** Outils mentionnés

- Chaos Mesh
- Grafana
- Kubernetes Autoscaler
- GitOps

### Questions & Réponses (38:00 - 40:00)

**[38:00 - 40:00]** Session Q&A

- Répondre aux questions de l'audience
- Partager des ressources supplémentaires
- Donner accès au code source du jeu

**🔧 Nettoyage final :**

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
curl "https://my.chaos.leclerc.biz/api/admin/reset-votes"
```

---

## 📋 CHECKLIST PRÉ-PRÉSENTATION

### Technique

- [ ] Cluster Kubernetes opérationnel
- [ ] Labels sur les nœuds appliqués
- [ ] Application déployée et accessible
- [ ] Grafana dashboard configuré
- [ ] Système de vote fonctionnel
- [ ] Toutes les commandes curl testées
- [ ] Backup du cluster (au cas où)

### Présentation

- [ ] Slides de backup préparés
- [ ] Démo vidéo (plan B si problème réseau)
- [ ] QR code pour le vote affiché
- [ ] Timer visible pour le timing
- [ ] Micro et audio testés

### Logistique

- [ ] Connexion Internet stable
- [ ] VPN configuré (si nécessaire)
- [ ] Batterie chargée
- [ ] Eau à portée de main
- [ ] Contact tech support disponible

---

## 🎯 CONSEILS DE PRÉSENTATION

### Timing

- **Respecter les 40 minutes** : 3 min pitch + 30 min jeu + 7 min conclusion
- **Avoir un timer visible** pour vous et l'audience
- **Prévoir 2 min de buffer** pour les imprévus

### Engagement

- **Encourager le débat** pendant les votes
- **Célébrer les bonnes réponses** avec enthousiasme
- **Dédramatiser les échecs** : "C'est pour ça qu'on teste !"
- **Utiliser l'humour** : "Bienvenue dans la vie d'un SRE à 3h du matin"

### Technique

- **Avoir un plan B** : démo vidéo si problème réseau
- **Tester TOUT** 30 minutes avant
- **Garder un terminal de secours** ouvert
- **Monitorer Grafana** en permanence

### Storytelling

- **Créer de la tension** : "Le téléphone sonne..."
- **Utiliser des métaphores** : "Death Spiral", "Split Brain"
- **Rendre ça personnel** : "Vous êtes l'équipe de garde"
- **Finir sur une note positive** : "Vous avez survécu !"

---

## 📚 RESSOURCES COMPLÉMENTAIRES

### Pour aller plus loin

- [Principles of Chaos Engineering](https://principlesofchaos.org/)
- [Chaos Mesh Documentation](https://chaos-mesh.org/)
- [Google SRE Book](https://sre.google/books/)
- Code source du jeu : `https://github.com/votre-repo/chaos-game`

### Contact

- Twitter/X : @votre_handle
- LinkedIn : Votre profil
- Email : <votre@email.com>

---

**Bonne présentation ! 🚀**
