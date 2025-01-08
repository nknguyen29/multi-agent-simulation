# Simulation Soirée

- Soirée étudiante  
- Jauge de “satisfactions” pour chacun  
- Gestion des files d’attente

## Lancement du projet

Dans le dossier `settings/settings.json`, vous pouvez modifier les paramètres de la simulation.
```json
{
  "agents": {
    "initialNumber": 40,
    "drunkennessMalus": 3
  }
}
```

`drunkennessMalus` correspond à la pénalité en cas de niveau d'alcollémie supérieur à 50%.
Plus il est élevé, plus la pénalité est forte. (minimum 1 = pas de pénalité)


Pour lancer la simulation, exécutez la commande `go run .`.

## Problématique

- Comment maximiser les satisfactions des participants en fonction de leur budget ?  
- Comment maximiser les satisfactions des participants en fonction du placement  
- Comment maximiser le déroulement d’une soirée en minimisant le budget

## Composants

### Agent Générique

L'agent générique constitue la base du système. Il implémente le cycle PDA et définit les interactions avec l'environnement. Chaque agent possède un rayon de vision, une position et une mémoire des perceptions.

La phase de perception collecte les données sur l'environnement. Elle enregistre la position des participants, les zones, les stands, la densité de la foule et le niveau sonore. Le calcul du niveau sonore intègre le bruit de base, le nombre de participants et le type de zone.

La phase de délibération traite les informations perçues. Elle produit une décision qui contient l'action à exécuter, les cibles et le niveau d'urgence. La phase d'action exécute ensuite cette décision. L'agent se déplace dans l'espace selon des coordonnées cartésiennes. Les distances suivent le calcul euclidien.

### Agent de Sécurité

L'agent de sécurité surveille une zone assignée. Il effectue des patrouilles et contrôle les participants. Son système de perception détecte les comportements à risque dans son périmètre de surveillance.

La patrouille s'effectue sur des points de contrôle définis autour du centre de la zone. Le rayon de patrouille mesure 5 unités. L'agent marque un arrêt de 5 secondes à chaque point. Les patrouilles se répètent à un intervalle fixe de 30 secondes.

Le système de prise de décision de l'agent de sécurité suit un ordre de priorité strict. Il intervient en premier lieu auprès des participants dont le taux d'alcool dépasse 80%. Il vérifie ensuite la présence de boissons externes. En l'absence de ces situations, il poursuit sa patrouille de routine. Le reste du temps est consacré à la surveillance générale de sa zone.

L'agent dispose de plusieurs moyens d'action. Il peut expulser des participants, contrôler les entrées et gérer l'occupation des zones. Sa présence contribue au calcul du niveau de sécurité global de la simulation.

### Participants

Les participants incarnent les clients de la soirée. Le comportement d'un participant découle de son profil de personnalité. Un participant de type ECONOMICAL concentre ses décisions sur la gestion de son budget. Le PARTY_LOVER recherche les occasions de boire et de danser. Le FOODIE centre ses activités sur la nourriture. Le SOCIAL privilégie les interactions avec les autres participants.

L'état d'un participant se mesure par plusieurs variables. Le niveau d'alcool indique son degré d'ivresse. Les besoins physiologiques comprennent la faim, la soif et les toilettes. La fatigue affecte ses capacités d'action. L'envie de danser influence ses choix d'activité. Les besoins sociaux déterminent ses interactions. Ces variables évoluent sur une échelle de 0 à 100.

Le processus de décision suit une hiérarchie des besoins. Un besoin urgent d'utiliser les toilettes (supérieur à 80) prime sur toute autre action. La soif devient prioritaire au-delà de 60. L'envie de danser détermine les actions quand elle dépasse 70. Les besoins sociaux motivent les interactions à partir de 50.

La satisfaction d'un participant résulte de plusieurs facteurs. Le confort physique découle de la satisfaction des besoins corporels. La satisfaction liée aux consommations dépend des boissons et de la nourriture ingérées. L'appréciation de la musique influence le plaisir de la soirée. Les relations sociales impactent le moral. La gestion du budget affecte la satisfaction générale. L'intégration au groupe modifie le comportement.

Les participants se regroupent selon des affinités. Un groupe comprend un leader qui influence les décisions collectives. Les membres se retrouvent à un point de rendez-vous défini. Ils maintiennent une distance maximum de 10 unités entre eux. Une séparation ne peut excéder 300 secondes.

Un participant met fin à sa soirée dans plusieurs cas. Une satisfaction inférieure au seuil minimum pendant 600 secondes entraîne son départ. Un taux d'alcool supérieur à 80% provoque une intervention de la sécurité. Le départ de ses amis peut le pousser à partir. Une expulsion par la sécurité termine sa participation.

### Interactions Agent de Sécurité - Participants

Les agents de sécurité exercent un contrôle sur les participants. Ils surveillent le taux d'alcool de chacun. Ils empêchent l'introduction de boissons externes. Ils régulent l'occupation des zones pour éviter la surpopulation.

Les participants interagissent dans un rayon de 2 unités. Ils constituent des groupes qui partagent des activités. Les membres d'un groupe s'influencent mutuellement dans leurs décisions. Les actions d'un participant affectent le comportement de ses pairs.

L'environnement évolue selon l'activité des participants. Le nombre de personnes modifie la densité de la foule. Les déplacements et les interactions génèrent du bruit. Ces changements influencent en retour le comportement des participants.

Le système définit des limites pour chaque variable. Le taux d'alcool ne peut dépasser 100. La satisfaction maximale atteint 100. La sécurité intervient au seuil de 80. La satisfaction minimum requise s'établit à 30.

Le temps structure le déroulement de la simulation. Un participant ne tolère pas une insatisfaction au-delà de 600 secondes. Un membre de groupe accepte une séparation de 300 secondes maximum. Les patrouilles de sécurité suivent un cycle de 30 secondes.

Les distances déterminent les interactions possibles. Les participants communiquent à 2 unités de distance. Le déplacement s'effectue à la vitesse de 1 unité. La patrouille couvre un rayon de 5 unités. Les membres d'un groupe restent dans un rayon de 10 unités.

### Les Zones

Une zone représente un espace physique dans la simulation. La zone comporte une capacité maximale de participants. Elle possède une position dans l'espace et un type qui définit sa fonction. Les stands de service se placent dans les zones pour servir les participants.

L'état d'une zone se mesure par son taux d'occupation. Le calcul divise le nombre de participants par la capacité maximale. Une file d'attente se forme quand la zone atteint sa capacité. Les participants en file attendent qu'une place se libère.

La zone gère l'entrée des participants. Un participant entre si la capacité le permet. La zone l'ajoute à la file d'attente dans le cas contraire. Le départ d'un participant libère une place. La zone admet alors le premier participant de la file.

Chaque zone calcule son efficacité de service. Elle compte le nombre de participants servis par les stands. Elle compare ce nombre à la capacité de service des stands. Ce ratio indique la performance de la zone.

La zone identifie les participants dans un rayon donné. Elle calcule la distance entre chaque participant et un point de référence. Elle retourne la liste des participants dans ce rayon. Cette fonction permet les interactions de proximité.

La zone trouve le stand le plus proche d'une position. Elle compare les distances entre la position et chaque stand du type demandé. Elle retourne le stand avec la distance minimale. Les participants utilisent cette fonction pour accéder aux services.

### l'Environnement

L'environnement constitue l'espace global de la simulation. Il contient l'ensemble des zones, des participants et des agents de sécurité. Il définit les limites physiques par une largeur et une hauteur. Il comporte un point d'entrée pour les nouveaux participants.

L'état de l'environnement combine plusieurs mesures. Le niveau sonore global résulte de l'activité des zones. Le taux d'occupation indique la densité de population. Le niveau de sécurité dépend du nombre d'agents et d'incidents.

L'environnement permet l'ajout de nouvelles zones. Une zone requiert un type, une position et une capacité maximale. L'environnement conserve la liste des zones créées. Il les met à disposition des agents pour leurs déplacements.

L'intégration des participants s'effectue par l'environnement. Il enregistre chaque nouveau participant dans sa liste. Il maintient le compte des participants présents. Il permet leur retrait quand ils quittent la soirée.

Les agents de sécurité rejoignent l'environnement par une procédure similaire. L'environnement associe les agents aux zones. Il conserve leur liste pour la gestion de la sécurité. Il calcule leur répartition dans l'espace.

Les stands s'ajoutent aux zones par l'environnement. Un stand nécessite un type et une zone d'affectation. L'environnement conserve la carte des stands disponibles. Il les rend accessibles aux participants.

L'environnement identifie la zone à une position donnée. Il vérifie la présence d'une zone dans un rayon de 5 unités du point. Cette fonction permet aux agents de repérer les zones accessibles.

La recherche de zone par type passe par l'environnement. Il parcourt sa liste de zones. Il retourne la première zone du type demandé. Les agents utilisent cette fonction pour atteindre des zones spécifiques.

L'état de l'environnement évolue dans le temps. Le calcul du taux d'occupation global utilise les données des zones. Le niveau sonore augmente avec l'activité des participants. Le niveau de sécurité reflète la présence des agents.

L'environnement autorise le retrait des participants. Il les supprime de sa liste de participants actifs. Dans ce cas, les zones libèrent leurs places, et les groupes d'amis mettent à jour leur composition.
