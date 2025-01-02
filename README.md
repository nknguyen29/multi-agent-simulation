# Simulation Soirée

- Soirée étudiante  
- Jauge de “satisfactions” pour chacun  
- Gestion des files d’attente

## Problématique

- Comment maximiser les satisfactions des participants en fonction de leur budget ?  
- Comment maximiser les satisfactions des participants en fonction du placement  
- Comment maximiser le déroulement d’une soirée en minimisant le budget

## Composants

- Environnement : parking de BF  
- Agents : Participants (étudiants), Agents de sécurité, ((Equipe Gestion))  
- Objets: nourriture, boissons, argent, (stand),  
- Paramètres :
  - Changer le nombre d’agents de sécurité à l’entrée (budget)
  - Modifier la capacité des stands(servir en même temps à plusieurs participants) / scènes / toilettes  
  - modifier les prix (pas cher, normal, cher…)

## Participants

- Méthode:  
  - Déplacement()  
- Comportement:  
  - Evite les gens qui sont trop ivres  
  - Veut satisfaire ses envie  
  - Si ses envie sont trop peu satisfaite, il part  
  - Va aux toilettes dès que sa jauge est pleine(plus il boit, plus c’est rapide)  
  - personnalité :
    - économes  
    - fêtards  
    - gourmands  
    - sociables  

- Attributs :
  - niveau d’ivresse, score sur 100 par exemple  
  - envie de boissons (être entre xx% et xx% niveau d’ivresse par exemple)  
  - envie de nourriture(jauge de faim)  
  - envie de musique  
  - satisfaire son besoin d’espace perso  
  - Relation d'amitié (si 1 part, tout le monde part)  
  - Champ de vision  
  - Nb de boisson venu avec (peut faire monter le niveau d’ivresse à  xx% juste après l’entrée par exemple)  
  - envie de toilette  
  - budget  

## Agents de sécurité

- Paramètre:  
  - Changer le nombre d’agents de sécurité à l’entrée (budget)  
- Comportement:  
  - Débute à l’entrée, plus il y des gens, plus les agents font faire des rondes
  - Ne fait pas rentrer les participants avec de la nourriture ou de la boisson  
  - Vire les participants trop ivres  
- Méthode:  
  - Prendre un participant et le virer()  
  - Surveiller la soirée()

- Attributs:  
  - Champ de vision

## Équipe Gestion
