package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	MongoURI      = "mongodb://localhost:27017"
	DBName        = "cryptoExchange"
	CollName      = "market_buckets"
	TotalPods     = 20
	WriteInterval = 100
)

type MarketBucket struct {
	Symbol    string    `bson:"symbol"`
	UpdatedAt time.Time `bson:"updated_at"`
	// Stats: Dinamik yapı. stats.BUY.TR.vol, stats.BUY.TR.count
	Stats bson.M `bson:"stats"`
}

var client *mongo.Client
var collection *mongo.Collection

func main() {

	var err error
	client, err = mongo.Connect(context.TODO(), options.Client().ApplyURI(MongoURI))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.TODO())

	collection = client.Database(DBName).Collection(CollName)

	collection.Indexes().CreateOne(context.TODO(), mongo.IndexModel{
		Keys:    bson.D{{Key: "symbol", Value: 1}},
		Options: options.Index().SetUnique(true),
	})

	collection.DeleteMany(context.TODO(), bson.M{})
	fmt.Println("🚀 Borsa Sistemi Başlatılıyor...")

	var wg sync.WaitGroup
	for i := 1; i <= TotalPods; i++ {
		wg.Add(1)
		go runTraderPod(i)
	}

	http.HandleFunc("/", serveDashboard)
	http.HandleFunc("/api/stats", serveStats)

	fmt.Println("🌍 Dashboard: http://localhost:8080 adresinde aktif!")
	log.Fatal(http.ListenAndServe(":8080", nil))

	wg.Wait()
}

func runTraderPod(podID int) {
	symbols := []string{"BTC", "ETH", "ARKM"}
	sides := []string{"BUY", "SELL"}
	countries := []string{"TR", "US", "DE"}

	for {
		sym := symbols[rand.Intn(len(symbols))]
		side := sides[rand.Intn(len(sides))]
		country := countries[rand.Intn(len(countries))]
		amount := rand.Float64() * 10.0

		// --- MONGODB ATOMIC UPDATE ---
		// Burası "Data Locality" ilkesidir.
		// Veri hiyerarşisi: stats -> SIDE -> COUNTRY -> {count, volume}
		// Örn Path: stats.BUY.TR.vol

		volPath := fmt.Sprintf("stats.%s.%s.vol", side, country)
		countPath := fmt.Sprintf("stats.%s.%s.count", side, country)

		update := bson.M{
			"$inc": bson.M{
				volPath:   amount,
				countPath: 1,
			},
			"$set": bson.M{
				"updated_at": time.Now(),
			},
		}

		_, err := collection.UpdateOne(context.TODO(),
			bson.M{"symbol": sym},
			update,
			options.Update().SetUpsert(true),
		)

		if err != nil {
			log.Printf("Pod %d Yazma Hatası: %v", podID, err)
		}

		sleepTime := time.Duration(rand.Intn(WriteInterval) + 50)
		time.Sleep(time.Millisecond * sleepTime)
	}
}

func serveStats(w http.ResponseWriter, r *http.Request) {
	cursor, err := collection.Find(context.TODO(), bson.M{})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	var results []MarketBucket
	if err = cursor.All(context.TODO(), &results); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

const htmlTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>Crypto Exchange Monitor</title>
    <style>
        body { font-family: 'Courier New', monospace; background: #0d1117; color: #c9d1d9; padding: 20px; }
        .card { background: #161b22; border: 1px solid #30363d; padding: 15px; margin-bottom: 20px; border-radius: 6px; }
        h1 { color: #58a6ff; }
        h3 { border-bottom: 1px solid #30363d; padding-bottom: 5px; }
        .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 20px; }
        table { width: 100%; border-collapse: collapse; margin-top: 10px; font-size: 0.9em; }
        th, td { text-align: left; padding: 8px; border-bottom: 1px solid #21262d; }
        th { color: #8b949e; }
        .buy { color: #3fb950; }
        .sell { color: #f85149; }
        .pod-status { font-size: 0.8em; color: #8b949e; margin-bottom: 20px;}
    </style>
</head>
<body>
    <h1>🚀 High-Frequency Exchange Monitor</h1>
    <div class="pod-status">⚡ Active Simulation: 20 Concurrent Pods | Target: 60-100 writes/sec | Pattern: Intra-Document Hypercube</div>
    
    <div id="app" class="grid">Loading Real-time Data...</div>

    <script>
        async function fetchData() {
            try {
                const res = await fetch('/api/stats');
                const data = await res.json();
                render(data);
            } catch (e) { console.error(e); }
        }

        function render(data) {
            const container = document.getElementById('app');
            if (!data || data.length === 0) {
                container.innerHTML = "Waiting for current minute data...";
                return;
            }

            container.innerHTML = data.map(coin => {
                let html = '<div class="card">';
                html += '<h3>' + coin.Symbol + ' <span style="float:right; font-size:0.7em">' + new Date(coin.UpdatedAt).toLocaleTimeString() + '</span></h3>';
                
                // Recursive rendering of stats map is tricky in vanilla JS, let's flatten it manually for demo
                const sides = coin.Stats || {};
                
                ['BUY', 'SELL'].forEach(side => {
                    const countries = sides[side] || {};
                    html += '<h4 class="' + side.toLowerCase() + '">' + side + ' Orders</h4>';
                    html += '<table><thead><tr><th>Country</th><th>Count</th><th>Vol</th></tr></thead><tbody>';
                    
                    Object.keys(countries).sort().forEach(country => {
                        const metrics = countries[country];
                        html += '<tr>';
                        html += '<td>' + country + '</td>';
                        html += '<td>' + metrics.count + '</td>';
                        html += '<td>' + metrics.vol.toFixed(4) + '</td>';
                        html += '</tr>';
                    });
                    html += '</tbody></table>';
                });

                html += '</div>';
                return html;
            }).join('');
        }

        setInterval(fetchData, 1000); // 1 saniyede bir güncelle
        fetchData();
    </script>
</body>
</html>
`

func serveDashboard(w http.ResponseWriter, r *http.Request) {
	t, _ := template.New("dash").Parse(htmlTemplate)
	t.Execute(w, nil)
}
