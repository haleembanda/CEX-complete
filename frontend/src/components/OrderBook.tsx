"use client";

import { useEffect, useState } from "react";

type Order = {
    Price: number;
    Amount: number;
};

type OrderBookData = {
    bids: Order[];
    asks: Order[];
};

export default function OrderBook() {
    const [data, setData] = useState<OrderBookData>({ bids: [], asks: [] });

    useEffect(() => {
        const fetchOrderBook = async () => {
            try {
                // In dev, rewrites handle /api -> 127.0.0.1:8080 
                // But /orderbook is at root in backend currently.
                // Wait, backend routes are /orders and /orderbook.
                // My rewrite matches /api/:path*.
                // So I should fetch /api/orderbook which maps to http://127.0.0.1:8080/orderbook

                const res = await fetch("/api/orderbook");
                if (res.ok) {
                    const json = await res.json();
                    // Backend returns { bids: [...], asks: [...] }
                    // If empty, it might be null, so fallback
                    setData({
                        bids: json.bids || [],
                        asks: json.asks || []
                    });
                }
            } catch (e) {
                console.error("Failed to fetch orderbook", e);
            }
        };

        fetchOrderBook();
        const interval = setInterval(fetchOrderBook, 1000); // 1s polling
        return () => clearInterval(interval);
    }, []);

    return (
        <div className="w-96 bg-gray-900 border border-gray-800 rounded-lg p-4">
            <h2 className="text-gray-200 font-semibold mb-3">Order Book</h2>

            {/* Asks (Sells) - Red */}
            <div className="flex flex-col-reverse space-y-reverse space-y-1 mb-2 max-h-48 overflow-y-auto">
                {data.asks.length === 0 && <div className="text-gray-500 text-xs">No asks</div>}
                {data.asks.map((ask, i) => (
                    <div key={i} className="flex justify-between text-xs hover:bg-gray-800 p-1 cursor-pointer">
                        <span className="text-red-500 font-mono">{ask.Price.toFixed(2)}</span>
                        <span className="text-gray-300">{ask.Amount.toFixed(4)}</span>
                    </div>
                ))}
            </div>

            <div className="text-center py-2 border-y border-gray-800 text-lg font-bold text-white">
                {data.bids.length > 0 ? data.bids[0].Price.toFixed(2) : "--.--"}
                <span className="text-gray-500 text-xs ml-2">USD</span>
            </div>

            {/* Bids (Buys) - Green */}
            <div className="flex flex-col space-y-1 mt-2 max-h-48 overflow-y-auto">
                {data.bids.length === 0 && <div className="text-gray-500 text-xs">No bids</div>}
                {data.bids.map((bid, i) => (
                    <div key={i} className="flex justify-between text-xs hover:bg-gray-800 p-1 cursor-pointer">
                        <span className="text-green-500 font-mono">{bid.Price.toFixed(2)}</span>
                        <span className="text-gray-300">{bid.Amount.toFixed(4)}</span>
                    </div>
                ))}
            </div>
        </div>
    );
}
