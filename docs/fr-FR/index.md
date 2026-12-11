---
title: Pure ERP — documentation du MVP
layout: default
lang: fr-FR
---

{% include docs-controls.html locale="fr-FR" language_label="Langue" theme_label="Thème" system_label="Système" light_label="Clair" dark_label="Sombre" %}

# Pure ERP

Cette documentation présente les fonctions déjà disponibles, leurs références dans le code et les travaux restants pour le MVP. Les captures montrent l’interface avec des données de démonstration.

## État actuel

- **Socle et accès :** services Go avec Connect et Protocol Buffers, interface Angular Material, CockroachDB avec TLS. Connexion, sélection du magasin après vérification du mot de passe, nouvelle validation de l’adhésion, TOTP obligatoire pour les administrateurs et autorisations vérifiées par l’API. Les nouveaux mots de passe font au moins 12 caractères. Invitations et récupération de mot de passe restent à faire; SMTP sera configurable.
- **Catégories et produits :** création et modification des catégories; recherche, modification, activation et désactivation des produits. Le prix de vente est obligatoire, y compris à zéro. Images JPG, PNG ou WebP jusqu’à 5 Mo. Les changements sont audités.
- **Stock :** solde initial, réceptions, corrections par inventaire physique, journal immuable, historique et rapprochement. Une baisse nécessite un administrateur; le stock négatif est refusé. Les écritures sont protégées contre les doublons par idempotence.
- **Caisses :** l’administrateur configure les terminaux dans Paramètres. Administrateurs et vendeurs voient les terminaux actifs et peuvent ouvrir ou fermer une session; une seule session ouverte est permise par terminal. Seul l’administrateur inscrit directement un apport ou un retrait. Le vendeur peut demander un apport ou un retrait; l’administrateur accepte ou refuse la demande. Une demande en attente empêche la fermeture de la caisse.
- **Interface :** routes `/catalog/categories`, `/catalog/products`, `/inventory`, `/settings/cash-registers` et `/cash`. L’application offre 25 langues (les 24 langues officielles de l’UE et le portugais du Brésil). Le thème suit le système par défaut; les choix clair et sombre sont aussi disponibles et mémorisés.

**Références du code:** [app.ts](https://github.com/PuraFome/Pure-ERP/blob/main/web/src/app/app.ts) · [catalog](https://github.com/PuraFome/Pure-ERP/tree/main/internal/catalog) · [inventory](https://github.com/PuraFome/Pure-ERP/tree/main/internal/inventory) · [cash](https://github.com/PuraFome/Pure-ERP/tree/main/internal/sales)

## Captures d’écran

{% include docs-screenshot.html locale="fr-FR" screen="categories" alt="Catégories" light_label="Clair" dark_label="Sombre" %}

{% include docs-screenshot.html locale="fr-FR" screen="products" alt="Produits" light_label="Clair" dark_label="Sombre" %}

{% include docs-screenshot.html locale="fr-FR" screen="inventory" alt="Stock" light_label="Clair" dark_label="Sombre" %}

{% include docs-screenshot.html locale="fr-FR" screen="cash-registers" alt="Terminaux de caisse" light_label="Clair" dark_label="Sombre" %}

{% include docs-screenshot.html locale="fr-FR" screen="cash-session" alt="Session de caisse ouverte" light_label="Clair" dark_label="Sombre" %}

{% include docs-screenshot.html locale="fr-FR" screen="sales" alt="Écran des ventes" light_label="Clair" dark_label="Sombre" %}

Un retour peut être partiel ou total. Seuls les articles approuvés pour la revente sont remis en stock ; le remboursement est plafonné aux paiements reçus et nécessite l’approbation d’un administrateur.

Les ventes sont enregistrées dans une session de caisse ouverte. Les paiements peuvent être répartis ; le reçu n’est pas un document fiscal.

## Tests et limites

L’intégration continue exécute les tests Go, les tests unitaires Angular et Playwright. Les tests navigateur utilisent une API simulée; ils ne prouvent ni les transactions CockroachDB ni une autorisation réelle par l’administration fiscale. Les tests de ventes concurrentes, d’isolation entre magasins et de restauration de sauvegarde restent à faire; la mesure automatique du contraste WCAG 2.2 AA aussi.

Les ventes ne modifient pas encore le solde de caisse. La fermeture est bloquée si le compteur de documents fiscaux non résolus dépasse zéro, mais le futur flux de vente et de documents ne l’alimente pas encore. NFC-e au Brésil et l’avertissement pour les autres pays sont prévus, pas implémentés.

## Plan actuel du MVP

1. Relier ventes et états fiscaux au solde et à la fermeture de la caisse; les demandes et décisions fonctionnent déjà.
2. Créer les ventes internes : panier, prix recalculé côté serveur, paiements fractionnés, idempotence et déduction atomique du stock.
3. Les retours sont implémentés dans l’API et sur `/sales` : le motif et les quantités destinées à la revente ou au rebut sont enregistrés ; seul un administrateur approuve un remboursement plafonné aux paiements reçus.
4. Réaliser NFC-e modèle 65 au Brésil : données fiscales validées par le comptable, certificat et CSC protégés, génération et signature XML, homologation à São Paulo, réponses et rejets SEFAZ, conservation XML/protocole, DANFE avec QR, annulation et contingence permise par l’État.
5. Ailleurs, afficher que la fiscalité est en développement et garder l’émission désactivée; étudier les intégrations nationales après le MVP.
6. Créer un catalogue public adaptatif et une file interne de demandes de réapprovisionnement.
7. Ajouter tableau de bord, rapports de vente/caisse/stock, import/export CSV, invitations et récupération par SMTP configurable.
8. Avant lancement, tester concurrence et isolation, vérifier traductions et accessibilité, démontrer sauvegarde/restauration et valider les procédures de confidentialité et fiscales brésiliennes.

[Langues officielles de l’UE](https://european-union.europa.eu/principles-countries-history/languages_en) · [Code source](https://github.com/PuraFome/Pure-ERP) · [Documentation principale en portugais brésilien]({{ '/' | relative_url }})


