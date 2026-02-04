docker buildx rm kube

docker buildx create --bootstrap --name=kube \
  --driver=kubernetes \
  --driver-opt="namespace=buildkit,image=moby/buildkit:master-rootless" \
  --config ./buildkitd.toml \
  --use


C'est crucial. Voici le **Master Runbook** avec **toutes les branches possibles**.

Peu importe ce que vote le public (A, B ou C), tu as la commande exacte à copier-coller.

**Note :** J'utilise l'URL `https://my.chaos.leclerc.biz` (basé sur ton ingress), mais si tu es en local, utilise `http://localhost:8080`.

# Préparation

### Label ds noeuds

```bash
kubectl label node aks-main-25894572-vmss000000   role=admin
kubectl label nodes aks-main-25894572-vmss000001  role=shop
kubectl label nodes aks-main-25894572-vmss000002  role=shop
```

---

# 🎭 MASTER RUNBOOK : TOUS LES SCÉNARIOS

### 🟢 0. WARM-UP (Avant la conf)

Pour être sûr que tout est propre.

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
curl "https://my.chaos.leclerc.biz/api/admin/reset-votes"
```

---

### 🔥 1. NIVEAU 1 : LATENCE (Slow Burn)

**1. Lancer le Niveau :**

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=1"
```

**2. Lancer le Symptôme (INIT) :**
*(Le site devient lent, le CPU monte)*

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_init"
```

**3. VERDICT : QU'EST-CE QU'ILS ONT VOTÉ ?**

| Vote Majoritaire | Ton Speech | **LA COMMANDE À LANCER** | Effet Visuel |
| :--- | :--- | :--- | :--- |
| **A (Scale-Out)** | "Mauvaise idée ! Vous saturez la base de données (Death Spiral)." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_scale_fail"` | Trafic s'effondre. Latence = 2s. |
| **B (Vertical Scale)** | "Risqué ! Les pods redémarrent en boucle (Kill Loop)." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_cpu_risk"` | Pods clignotent rouge/vert. |
| **C (Restart)** | "La solution brutale mais efficace (Memory Flush)." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l1_fix_restart"` | Pods disparaissent et reviennent verts. |

**4. Transition (Nettoyage avant la suite) :**
*(Si A ou B ont gagné, il faut réparer avant de passer au niveau 2)*

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

### 🧠 2. NIVEAU 2 : SPLIT BRAIN (Erreurs 500)

**1. Lancer le Niveau :**

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=2"
```

**2. Lancer le Symptôme (INIT) :**
*(Erreurs intermittentes sur la boutique)*

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_init"
```

**3. VERDICT : QU'EST-CE QU'ILS ONT VOTÉ ?**

| Vote Majoritaire | Ton Speech | **LA COMMANDE À LANCER** | Effet Visuel |
| :--- | :--- | :--- | :--- |
| **A (Flush IP)** | "Catastrophe ! Vous avez coupé tout le réseau." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_flush_fail"` | Erreur 500 permanente. Trafic à 0. |
| **B (Rollback)** | "Bravo ! Retour à la version stable." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_fix_rollback"` | Tout redevient vert immédiatement. |
| **C (Allow All)** | "C'est un placebo. Ça ne répare rien (Bug applicatif)." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l2_allow_useless"` | Rien ne change (ça bug encore). |

**4. Transition (Nettoyage) :**
*(Si A ou C ont gagné, il faut réparer)*

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
```

---

### 💀 3. NIVEAU 3 : NODE FAILURE (Site Down)

**1. Lancer le Niveau :**

```bash
curl "https://my.chaos.leclerc.biz/api/admin/level?set=3"
```

**2. Lancer le Symptôme (INIT) :**
*(Le site est inaccessible, Pods à 0)*

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_init"
```

**3. VERDICT : QU'EST-CE QU'ILS ONT VOTÉ ?**

| Vote Majoritaire | Ton Speech | **LA COMMANDE À LANCER** | Effet Visuel |
| :--- | :--- | :--- | :--- |
| **A (Force Reboot)** | "Panique inutile. Le nœud est physiquement mort." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_reboot_fail"` | Un pod rouge (Error) apparaît. Site toujours down. |
| **B (New Node)** | "La voie du Cloud Native ! Autoscaler activé." | `curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=l3_autoscale"` | Les pods remontent à 5. Site UP. |

---

### 🏁 4. FINALE (Conclusion)

Une fois les applaudissements terminés, tu remets tout au propre :

```bash
curl "https://my.chaos.leclerc.biz/api/admin/trigger?action=heal"
curl "https://my.chaos.leclerc.biz/api/admin/reset-votes"
```
