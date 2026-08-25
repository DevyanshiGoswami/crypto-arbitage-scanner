import './ArbitrageCard.css';

function ArbitrageCard({ asset }) {
  const formatCurrency = (value) => {
    return new Intl.NumberFormat('en-US', {
      style: 'currency',
      currency: 'USD',
      minimumFractionDigits: 2,
      maximumFractionDigits: 2,
    }).format(value);
  };

  return (
    <div className={`card ${asset.opportunity_detected ? 'card-opportunity' : 'card-normal'}`}>
      <div className="card-header">
        <h2 className="asset-symbol">{asset.symbol}</h2>
        <span className={`badge ${asset.opportunity_detected ? 'badge-success' : 'badge-neutral'}`}>
          {asset.opportunity_detected ? 'OPPORTUNITY DETECTED' : 'NO OPPORTUNITY'}
        </span>
      </div>

      <div className="card-body">
        <div className="prices-section">
          <h3>Exchange Prices</h3>
          <ul className="prices-list">
            {asset.prices.map((p, index) => (
              <li key={index} className="price-item">
                <span className="exchange-name">{p.exchange.charAt(0).toUpperCase() + p.exchange.slice(1)}</span>
                <span className="exchange-price">{formatCurrency(p.price)}</span>
              </li>
            ))}
          </ul>
        </div>


{/* Replace the entire price-comparison div with this */}
<div className="price-comparison">
  <h3>Price Comparison</h3>
  <div className="comparison-bars">
    {asset.prices.map((p, idx) => {
      const maxPrice = Math.max(...asset.prices.map(x => x.price));
      const minPrice = Math.min(...asset.prices.map(x => x.price));
      const range = maxPrice - minPrice;
      const widthPercent = range > 0 ? ((p.price - minPrice) / range) * 100 : 0;
      const isLowest = p.price === minPrice;
      const isHighest = p.price === maxPrice;
      
      return (
        <div key={idx} className="comparison-row">
          <div className="comparison-label">
            <span className={`exchange-badge ${isLowest ? 'lowest' : isHighest ? 'highest' : ''}`}>
              {p.exchange.charAt(0).toUpperCase() + p.exchange.slice(1)}
            </span>
          </div>
          <div className="comparison-bar-wrapper">
            <div 
              className="comparison-bar"
              style={{ width: `${Math.max(widthPercent, 5)}%` }}
            />
          </div>
          <div className="comparison-price">
            {formatCurrency(p.price)}
          </div>
        </div>
      );
    })}
  </div>
</div>

        <div className="metrics-section">
          <div className="metric-row">
            <span>Spread:</span>
            <span className={`metric-value ${asset.opportunity_detected ? 'text-success' : ''}`}>
              {asset.spread_percent.toFixed(2)}%
            </span>
          </div>
          
          {asset.opportunity_detected ? (
            <div className="opportunity-box">
              <div className="action-row buy">
                <span className="action-label">BUY</span>
                <span className="action-detail">
                  {asset.buy_exchange.charAt(0).toUpperCase() + asset.buy_exchange.slice(1)} @ {formatCurrency(asset.buy_price)}
                </span>
              </div>
              <div className="action-row sell">
                <span className="action-label">SELL</span>
                <span className="action-detail">
                  {asset.sell_exchange.charAt(0).toUpperCase() + asset.sell_exchange.slice(1)} @ {formatCurrency(asset.sell_price)}
                </span>
              </div>
            </div>
          ) : (
            <div className="no-opportunity-box">
              <p>No opportunity above threshold (0.5%)</p>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

export default ArbitrageCard;