package visualiseur

// genererHTML génère le contenu complet du fichier HTML
func genererHTML(donneesJSON string) string {
	return `<!DOCTYPE html>
<html lang="fr">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Lem-in - Visualisation</title>
    <style>` + genererCSS() + `
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🐜 LEM-IN > Visualize 🐜</h1>
            <div class="stats">
                <div class="stat">
                    <div class="stat-value" id="nbFourmis">0</div>
                    <div class="stat-label">Fourmis</div>
                </div>
                <div class="stat">
                    <div class="stat-value" id="nbTours">0</div>
                    <div class="stat-label">Tours</div>
                </div>
                <div class="stat">
                    <div class="stat-value" id="nbChemins">0</div>
                    <div class="stat-label">Chemins</div>
                </div>
            </div>
        </div>

        <div class="main-content">
            <div class="left-section">
                <div class="canvas-container">
                    <canvas id="canvas"></canvas>
                </div>

                <div class="legend-container">
                    <div class="legend">
                        <div class="legend-item">
                            <div class="legend-color" style="background: #28a745;"></div>
                            <span>Salle de départ</span>
                        </div>
                        <div class="legend-item">
                            <div class="legend-color" style="background: #dc3545;"></div>
                            <span>Salle d'arrivée</span>
                        </div>
                        <div class="legend-item">
                            <div class="legend-color" style="background: #6c757d;"></div>
                            <span>Salle normale</span>
                        </div>
                        <div class="legend-item">
                            <div class="legend-color" style="background: #667eea;"></div>
                            <span>Fourmi</span>
                        </div>
                    </div>
                </div>
            </div>

            <div class="controls">
                <div class="control-section">
                    <h3>⏯️ Contrôles</h3>
                    <button class="btn btn-primary" id="playBtn">▶️ Démarrer</button>
                    <button class="btn btn-secondary" id="pauseBtn">⏸️ Pause</button>
                    <button class="btn btn-secondary" id="resetBtn">🔄 Recommencer</button>
                </div>

                <div class="control-section">
                    <h3>⚡ Vitesse</h3>
                    <div class="slider-container">
                        <input type="range" id="speedSlider" min="1" max="10" value="1">
                        <div class="speed-value"><span id="speedValue">1</span>x</div>
                    </div>
                </div>

                <div class="control-section">
                    <h3>📊 Tour actuel</h3>
                    <div class="tour-info">
                        <div class="tour-number"><span id="tourActuel">0</span> / <span id="tourTotal">0</span></div>
                    </div>
                </div>

                <div class="control-section">
                    <h3>🛤️ Chemins utilisés</h3>
                    <div class="chemins-list" id="cheminsList"></div>
                </div>
            </div>
        </div>
    </div>

    <script>` + genererJavaScript(donneesJSON) + `
    </script>
</body>
</html>`
}
