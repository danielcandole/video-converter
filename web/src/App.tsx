import { useEffect, useState } from "react";

type apiResponse = {
  status: string;
};

function App() {
  const [status, setStatus] = useState("Checking backend...");

  useEffect(() => {
    async function checkBackend() {
      try {
        const response = await fetch("/landing/home");

        if (!response.ok) {
          throw new Error("Backend request failed");
        }

        const data: apiResponse = await response.json();

        setStatus(data.status);
      } catch {
        setStatus("Backend unavailable");
      }
    }

    checkBackend();
  }, []);

  return (
    <main>
      <h1>Video Converter</h1>
      <p>Backend status: {status}</p>
    </main>
  );
}

export default App;
