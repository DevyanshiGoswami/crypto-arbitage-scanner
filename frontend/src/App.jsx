import { useState, useEffect, useRef } from 'react';
import './App.css';
import ArbitrageCard from './components/ArbitrageCard';

function App() {
  const [assets, setAssets] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [lastUpdated, setLastUpdated] = useState(null);
  
  // Ref to manage fetch cancellation and prevent overlapping requests
  const abortControllerRef = useRef(null);

  const fetchData = async () => {
    // Cancel any ongoing request before starting a new one
    if (abortControllerRef.current) {
      abortControllerRef.current.abort();
    }
    
    const controller = new AbortController();
    abortControllerRef.current = controller;

    // Only show full loading spinner on initial load to prevent UI flicker
    const isInitialLoad = assets.length === 0;
    if (isInitialLoad) setLoading(true);
    setError(null);

    try {
      const response = await fetch('/api/v1/arbitrage', { signal: controller.signal });
      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
      const data = await response.json();
      setAssets(data.assets || []);
      setLastUpdated(new Date());
    } catch (err) {
      if (err.name === 'AbortError') return; // Ignore aborted requests
      setError('Failed to fetch data. Ensure the backend is running on port 8080.');
      console.error('Fetch error:', err);
    } finally {
      if (isInitialLoad) setLoading(false);
    }
  };

  useEffect(() => {
    fetchData(); // Initial fetch
    
    // Auto-refresh every 10 seconds
    const intervalId = setInterval(fetchData, 10000);

    // Cleanup on unmount
    return () => {
      clearInterval(intervalId);
      if (abortControllerRef.current) {
        abortControllerRef.current.abort();
      }
    };
  }, []); // Empty dependency array ensures this runs once on mount

  return (
    <div className="app-container">
      <header className="app-header">
        <div>
          <h1 className="app-title">Crypto Arbitrage Scanner</h1>
          <p className="app-subtitle">Real-time theoretical arbitrage opportunities</p>
        </div>
        <div className="header-controls">
          {lastUpdated && (
            <span className="last-updated">
              Last updated: {lastUpdated.toLocaleTimeString()}
            </span>
          )}
          <button 
            className="refresh-btn" 
            onClick={fetchData} 
            disabled={loading}
            aria-label="Refresh data"
          >
            {loading && assets.length === 0 ? 'Loading...' : 'Refresh'}
          </button>
        </div>
      </header>

      <main className="app-main">
        {error && (
          <div className="error-banner" role="alert">
            ⚠️ {error}
          </div>
        )}

        {loading && assets.length === 0 ? (
          <div className="loading-state">
            <div className="spinner"></div>
            <p>Scanning exchanges for arbitrage opportunities...</p>
          </div>
        ) : (
          <div className="cards-grid">
            {assets.map((asset) => (
              <ArbitrageCard key={asset.symbol} asset={asset} />
            ))}
          </div>
        )}
      </main>
    </div>
  );
}

export default App;