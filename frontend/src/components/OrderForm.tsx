"use client";

import { useState } from "react";

export default function OrderForm() {
    const [side, setSide] = useState<"buy" | "sell">("buy");
    const [type, setType] = useState<"limit" | "market">("limit");
    const [price, setPrice] = useState("");
    const [amount, setAmount] = useState("");
    const [isLoading, setIsLoading] = useState(false);

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        setIsLoading(true);

        try {
            const payload = {
                side,
                type,
                price: type === "limit" ? parseFloat(price) : 0,
                amount: parseFloat(amount),
            };

            const res = await fetch("/api/orders", {
                method: "POST",
                headers: { "Content-Type": "application/json" },
                body: JSON.stringify(payload),
            });

            if (!res.ok) {
                alert("Order failed");
            } else {
                // Success
                setAmount("");
                if (type === "limit") setPrice(""); // Keep price maybe?
            }
        } catch (err) {
            console.error(err);
        } finally {
            setIsLoading(false);
        }
    };

    return (
        <div className="bg-gray-900 border border-gray-800 rounded-lg p-4 w-96">
            <div className="flex space-x-2 mb-4">
                <button
                    onClick={() => setSide("buy")}
                    className={`flex-1 py-2 rounded font-bold ${side === "buy" ? "bg-green-600 text-white" : "bg-gray-800 text-gray-400"
                        }`}
                >
                    Buy
                </button>
                <button
                    onClick={() => setSide("sell")}
                    className={`flex-1 py-2 rounded font-bold ${side === "sell" ? "bg-red-600 text-white" : "bg-gray-800 text-gray-400"
                        }`}
                >
                    Sell
                </button>
            </div>

            <div className="flex space-x-2 mb-4 text-xs">
                <button
                    onClick={() => setType("limit")}
                    className={`flex-1 py-1 rounded border ${type === "limit" ? "border-blue-500 text-blue-500" : "border-gray-700 text-gray-400"
                        }`}
                >
                    Limit
                </button>
                <button
                    onClick={() => setType("market")}
                    className={`flex-1 py-1 rounded border ${type === "market" ? "border-blue-500 text-blue-500" : "border-gray-700 text-gray-400"
                        }`}
                >
                    Market
                </button>
            </div>

            <form onSubmit={handleSubmit} className="space-y-3">
                {type === "limit" && (
                    <div>
                        <label className="block text-gray-500 text-xs mb-1">Price (USD)</label>
                        <input
                            type="number"
                            value={price}
                            onChange={(e) => setPrice(e.target.value)}
                            className="w-full bg-gray-800 text-white p-2 rounded border border-gray-700 focus:border-blue-500 focus:outline-none"
                            placeholder="0.00"
                            step="0.01"
                            required
                        />
                    </div>
                )}

                <div>
                    <label className="block text-gray-500 text-xs mb-1">Amount (BTC)</label>
                    <input
                        type="number"
                        value={amount}
                        onChange={(e) => setAmount(e.target.value)}
                        className="w-full bg-gray-800 text-white p-2 rounded border border-gray-700 focus:border-blue-500 focus:outline-none"
                        placeholder="0.00"
                        step="0.0001"
                        required
                    />
                </div>

                <button
                    disabled={isLoading}
                    type="submit"
                    className={`w-full py-3 rounded font-bold text-white mt-4 ${side === "buy" ? "bg-green-600 hover:bg-green-500" : "bg-red-600 hover:bg-red-500"
                        } ${isLoading ? "opacity-50 cursor-not-allowed" : ""}`}
                >
                    {side === "buy" ? "Buy BTC" : "Sell BTC"}
                </button>
            </form>
        </div>
    );
}
