import OrderBook from "@/components/OrderBook";
import OrderForm from "@/components/OrderForm";

export default function Home() {
  return (
    <div className="min-h-screen bg-black text-gray-100 flex flex-col font-sans">
      {/* Header */}
      <header className="border-b border-gray-800 p-4 flex justify-between items-center bg-gray-900/50 backdrop-blur">
        <h1 className="text-xl font-bold bg-gradient-to-r from-blue-400 to-purple-500 bg-clip-text text-transparent">
          FUSION OBSERVATORY
        </h1>
        <div className="flex space-x-4 text-sm text-gray-400">
          <span>BTC/USD</span>
          <span className="text-green-400">$50,000.00</span>
        </div>
        <button className="bg-blue-600 px-4 py-2 rounded text-sm font-semibold hover:bg-blue-500">
          Connect Wallet
        </button>
      </header>

      {/* Main Content */}
      <main className="flex-1 p-6 grid grid-cols-12 gap-6">
        {/* Left Col - Chart (Placeholder) */}
        <div className="col-span-12 lg:col-span-8 bg-gray-900/30 border border-gray-800 rounded-xl p-4 flex items-center justify-center">
          <div className="text-gray-500">TradingView Chart Integration (Coming Soon)</div>
        </div>

        {/* Right Col - Order Book & Form */}
        <div className="col-span-12 lg:col-span-4 flex flex-col space-y-6">
          <OrderBook />
          <OrderForm />
        </div>
      </main>
    </div>
  );
}
