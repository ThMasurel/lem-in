package visualiseur

// genererJavaScript génère le code JavaScript pour l'animation
func genererJavaScript(donneesJSON string) string {
	return `
        // Données de la simulation
        const donnees = ` + donneesJSON + `;

        // Configuration du canvas
        const canvas = document.getElementById('canvas');
        const ctx = canvas.getContext('2d');

        // Ajuster la résolution du canvas
        function resizeCanvas() {
            const rect = canvas.getBoundingClientRect();
            canvas.width = rect.width * window.devicePixelRatio;
            canvas.height = rect.height * window.devicePixelRatio;
            ctx.scale(window.devicePixelRatio, window.devicePixelRatio);
            canvas.style.width = rect.width + 'px';
            canvas.style.height = rect.height + 'px';
        }
        resizeCanvas();
        window.addEventListener('resize', resizeCanvas);

        // État de l'animation
        let tourActuel = 0;
        let isPlaying = false;
        let animationInterval = null;
        let vitesse = 1;

        // Positions des fourmis avec interpolation
        const positionsFourmis = {};
        const positionsFourmisInterpolees = {};
        let progressionAnimation = 0;
        const DUREE_ANIMATION = 1000; // ms pour un déplacement complet

        // Couleurs pour les chemins
        const couleursChemin = [
            '#667eea', '#f093fb', '#4facfe', '#43e97b', '#fa709a',
            '#fee140', '#30cfd0', '#a8edea', '#fbc2eb', '#fdcbf1'
        ];

        // Initialiser les stats
        document.getElementById('nbFourmis').textContent = donnees.nbFourmis;
        document.getElementById('nbTours').textContent = donnees.mouvements.length;
        document.getElementById('nbChemins').textContent = donnees.chemins.length;
        document.getElementById('tourTotal').textContent = donnees.mouvements.length;

        // Afficher la liste des chemins
        const cheminsList = document.getElementById('cheminsList');
        donnees.chemins.forEach((chemin, index) => {
            const div = document.createElement('div');
            div.className = 'chemin-item';
            div.style.borderColor = couleursChemin[index % couleursChemin.length];
            div.innerHTML = ` + "`" + `
                <strong>Chemin ${index + 1}</strong> - ${donnees.distribution[index]} fourmis
                <div class="chemin-path">${chemin.join(' → ')}</div>
            ` + "`" + `;
            cheminsList.appendChild(div);
        });

        // Calculer les dimensions du graphe
        function calculerDimensions() {
            let minX = Infinity, maxX = -Infinity;
            let minY = Infinity, maxY = -Infinity;

            donnees.salles.forEach(salle => {
                minX = Math.min(minX, salle.x);
                maxX = Math.max(maxX, salle.x);
                minY = Math.min(minY, salle.y);
                maxY = Math.max(maxY, salle.y);
            });

            const padding = 50;
            const width = canvas.width / window.devicePixelRatio - padding * 2;
            const height = canvas.height / window.devicePixelRatio - padding * 2;

            const scaleX = width / (maxX - minX || 1);
            const scaleY = height / (maxY - minY || 1);
            const scale = Math.min(scaleX, scaleY) * 0.8;

            return { minX, minY, scale, padding, width, height };
        }

        // Convertir les coordonnées
        function toCanvasCoords(x, y) {
            const dim = calculerDimensions();
            return {
                x: (x - dim.minX) * dim.scale + dim.padding + (dim.width - (donnees.salles.reduce((max, s) => Math.max(max, s.x), 0) - dim.minX) * dim.scale) / 2,
                y: (y - dim.minY) * dim.scale + dim.padding + (dim.height - (donnees.salles.reduce((max, s) => Math.max(max, s.y), 0) - dim.minY) * dim.scale) / 2
            };
        }

        // Dessiner le graphe
        function dessinerGraphe() {
            const rect = canvas.getBoundingClientRect();
            ctx.clearRect(0, 0, rect.width, rect.height);

            // Dessiner les liens
            ctx.strokeStyle = '#ddd';
            ctx.lineWidth = 2;
            donnees.liens.forEach(lien => {
                const salle1 = donnees.salles.find(s => s.nom === lien.salle1);
                const salle2 = donnees.salles.find(s => s.nom === lien.salle2);
                if (salle1 && salle2) {
                    const pos1 = toCanvasCoords(salle1.x, salle1.y);
                    const pos2 = toCanvasCoords(salle2.x, salle2.y);
                    ctx.beginPath();
                    ctx.moveTo(pos1.x, pos1.y);
                    ctx.lineTo(pos2.x, pos2.y);
                    ctx.stroke();
                }
            });

            // Dessiner les chemins utilisés avec couleurs
            donnees.chemins.forEach((chemin, cheminIndex) => {
                ctx.strokeStyle = couleursChemin[cheminIndex % couleursChemin.length];
                ctx.lineWidth = 3;
                ctx.globalAlpha = 0.3;
                for (let i = 0; i < chemin.length - 1; i++) {
                    const salle1 = donnees.salles.find(s => s.nom === chemin[i]);
                    const salle2 = donnees.salles.find(s => s.nom === chemin[i + 1]);
                    if (salle1 && salle2) {
                        const pos1 = toCanvasCoords(salle1.x, salle1.y);
                        const pos2 = toCanvasCoords(salle2.x, salle2.y);
                        ctx.beginPath();
                        ctx.moveTo(pos1.x, pos1.y);
                        ctx.lineTo(pos2.x, pos2.y);
                        ctx.stroke();
                    }
                }
                ctx.globalAlpha = 1;
            });

            // Dessiner les salles
            donnees.salles.forEach(salle => {
                const pos = toCanvasCoords(salle.x, salle.y);

                // Couleur selon le type
                if (salle.type === 'start') {
                    ctx.fillStyle = '#28a745';
                } else if (salle.type === 'end') {
                    ctx.fillStyle = '#dc3545';
                } else {
                    ctx.fillStyle = '#6c757d';
                }

                // Dessiner le cercle
                ctx.beginPath();
                ctx.arc(pos.x, pos.y, 20, 0, Math.PI * 2);
                ctx.fill();

                // Bordure blanche
                ctx.strokeStyle = 'white';
                ctx.lineWidth = 3;
                ctx.stroke();

                // Nom de la salle
                ctx.fillStyle = 'white';
                ctx.font = 'bold 12px Arial';
                ctx.textAlign = 'center';
                ctx.textBaseline = 'middle';
                ctx.fillText(salle.nom, pos.x, pos.y);
            });
        }

        // Interpoler entre deux positions
        function interpolerPosition(pos1, pos2, progression) {
            return {
                x: pos1.x + (pos2.x - pos1.x) * progression,
                y: pos1.y + (pos2.y - pos1.y) * progression
            };
        }

        // Dessiner les fourmis avec animation fluide
        function dessinerFourmis() {
            Object.entries(positionsFourmis).forEach(([fourmiId, infoPosition]) => {
                // Récupérer la position interpolée ou calculer la position actuelle
                let pos;
                if (positionsFourmisInterpolees[fourmiId]) {
                    pos = positionsFourmisInterpolees[fourmiId];
                } else {
                    const salle = donnees.salles.find(s => s.nom === infoPosition.actuelle);
                    if (!salle) return;
                    pos = toCanvasCoords(salle.x, salle.y);
                }

                // Trouver le chemin de cette fourmi pour la couleur
                let couleur = '#667eea';
                let offset = 0;
                let fourmiIndex = 0;

                for (let i = 0; i < donnees.chemins.length; i++) {
                    const nbFourmis = donnees.distribution[i];
                    if (parseInt(fourmiId) <= offset + nbFourmis) {
                        couleur = couleursChemin[i % couleursChemin.length];
                        fourmiIndex = parseInt(fourmiId) - offset - 1;
                        break;
                    }
                    offset += nbFourmis;
                }

                // Calculer la position avec offset pour éviter superposition (réduit pendant le mouvement)
                const offsetMultiplier = positionsFourmisInterpolees[fourmiId] ? 0.3 : 1;
                const angleOffset = (fourmiIndex % 8) * (Math.PI * 2 / 8);
                const radiusOffset = Math.floor(fourmiIndex / 8) * 12;
                const offsetX = Math.cos(angleOffset) * (25 + radiusOffset) * offsetMultiplier;
                const offsetY = Math.sin(angleOffset) * (25 + radiusOffset) * offsetMultiplier;

                // Dessiner la fourmi
                ctx.fillStyle = couleur;
                ctx.beginPath();
                ctx.arc(pos.x + offsetX, pos.y + offsetY, 8, 0, Math.PI * 2);
                ctx.fill();

                // Bordure
                ctx.strokeStyle = 'white';
                ctx.lineWidth = 2;
                ctx.stroke();

                // Numéro de la fourmi
                ctx.fillStyle = 'white';
                ctx.font = 'bold 9px Arial';
                ctx.textAlign = 'center';
                ctx.textBaseline = 'middle';
                ctx.fillText(fourmiId, pos.x + offsetX, pos.y + offsetY);
            });
        }

        // Initialiser les positions des fourmis
        function initialiserFourmis() {
            const salleStart = donnees.salles.find(s => s.type === 'start').nom;
            for (let i = 1; i <= donnees.nbFourmis; i++) {
                positionsFourmis[i] = {
                    precedente: salleStart,
                    actuelle: salleStart,
                    suivante: null
                };
            }
        }

        // Préparer le prochain tour (définir les destinations)
        function preparerProchainTour() {
            if (tourActuel < donnees.mouvements.length) {
                const mouvements = donnees.mouvements[tourActuel];
                mouvements.forEach(mouvement => {
                    if (positionsFourmis[mouvement.FourmiID]) {
                        positionsFourmis[mouvement.FourmiID].suivante = mouvement.Salle;
                    }
                });
                return true;
            }
            return false;
        }

        // Mettre à jour les positions interpolées
        function updateAnimationFrame(timestamp) {
            if (!isPlaying) return;

            if (!window.lastFrameTime) window.lastFrameTime = timestamp;
            const deltaTime = timestamp - window.lastFrameTime;
            window.lastFrameTime = timestamp;

            progressionAnimation += (deltaTime * vitesse) / DUREE_ANIMATION;

            if (progressionAnimation >= 1) {
                // Fin de l'animation, valider les positions
                Object.keys(positionsFourmis).forEach(fourmiId => {
                    const info = positionsFourmis[fourmiId];
                    if (info.suivante) {
                        info.precedente = info.actuelle;
                        info.actuelle = info.suivante;
                        info.suivante = null;
                    }
                });

                progressionAnimation = 0;
                tourActuel++;
                document.getElementById('tourActuel').textContent = tourActuel;

                // Nettoyer les positions interpolées
                Object.keys(positionsFourmisInterpolees).forEach(key => {
                    delete positionsFourmisInterpolees[key];
                });

                if (tourActuel >= donnees.mouvements.length) {
                    pause();
                    dessinerGraphe();
                    dessinerFourmis();
                    return;
                }

                // Préparer le tour suivant
                preparerProchainTour();
            } else {
                // Interpoler les positions
                Object.keys(positionsFourmis).forEach(fourmiId => {
                    const info = positionsFourmis[fourmiId];
                    if (info.suivante) {
                        const salleActuelle = donnees.salles.find(s => s.nom === info.actuelle);
                        const salleSuivante = donnees.salles.find(s => s.nom === info.suivante);

                        if (salleActuelle && salleSuivante) {
                            const pos1 = toCanvasCoords(salleActuelle.x, salleActuelle.y);
                            const pos2 = toCanvasCoords(salleSuivante.x, salleSuivante.y);

                            // Fonction d'easing pour un mouvement plus fluide
                            const easeProgress = easeInOutQuad(progressionAnimation);
                            positionsFourmisInterpolees[fourmiId] = interpolerPosition(pos1, pos2, easeProgress);
                        }
                    }
                });
            }

            dessinerGraphe();
            dessinerFourmis();
            requestAnimationFrame(updateAnimationFrame);
        }

        // Fonction d'easing
        function easeInOutQuad(t) {
            return t < 0.5 ? 2 * t * t : -1 + (4 - 2 * t) * t;
        }

        // Contrôles
        function play() {
            if (!isPlaying) {
                isPlaying = true;
                window.lastFrameTime = null;

                // Préparer le premier tour si nécessaire
                if (tourActuel === 0 || !Object.values(positionsFourmis).some(info => info.suivante !== null)) {
                    preparerProchainTour();
                }

                requestAnimationFrame(updateAnimationFrame);
            }
        }

        function pause() {
            isPlaying = false;
            window.lastFrameTime = null;
        }

        function reset() {
            pause();
            tourActuel = 0;
            progressionAnimation = 0;
            document.getElementById('tourActuel').textContent = 0;

            // Nettoyer les positions interpolées
            Object.keys(positionsFourmisInterpolees).forEach(key => {
                delete positionsFourmisInterpolees[key];
            });

            initialiserFourmis();
            dessinerGraphe();
            dessinerFourmis();
        }

        // Event listeners
        document.getElementById('playBtn').addEventListener('click', play);
        document.getElementById('pauseBtn').addEventListener('click', pause);
        document.getElementById('resetBtn').addEventListener('click', reset);

        document.getElementById('speedSlider').addEventListener('input', (e) => {
            vitesse = parseInt(e.target.value);
            document.getElementById('speedValue').textContent = vitesse;
        });

        // Initialisation
        initialiserFourmis();
        dessinerGraphe();
        dessinerFourmis();
`
}
