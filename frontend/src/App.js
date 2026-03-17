import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

function App() {
  const [status, setStatus] = useState('Loading...');
  const [items, setItems] = useState([]);
  const [newItem, setNewItem] = useState('');

  useEffect(() => {
    checkAPI();
    loadItems();
  }, []);

  const checkAPI = async () => {
    try {
      const response = await axios.get('/api/health');
      setStatus('Connected to API ✓');
    } catch (error) {
      setStatus('API connection failed');
    }
  };

  const loadItems = async () => {
    try {
      const response = await axios.get('/api/items');
      setItems(response.data);
    } catch (error) {
      console.error('Failed to load items:', error);
    }
  };

  const addItem = async () => {
    if (!newItem.trim()) return;
    try {
      await axios.post('/api/items', { text: newItem });
      setNewItem('');
      loadItems();
    } catch (error) {
      console.error('Failed to add item:', error);
    }
  };

  const deleteItem = async (id) => {
    try {
      await axios.delete(`/api/items/${id}`);
      loadItems();
    } catch (error) {
      console.error('Failed to delete item:', error);
    }
  };

  return (
    <div className="App">
      <header>
        <h1>📝 Your Application</h1>
        <p className="subtitle">create a todo app</p>
        <p className="status">{status}</p>
      </header>
      <main>
        <div className="add-item">
          <input
            type="text"
            placeholder="Add new item..."
            value={newItem}
            onChange={(e) => setNewItem(e.target.value)}
            onKeyPress={(e) => e.key === 'Enter' && addItem()}
          />
          <button onClick={addItem}>Add</button>
        </div>
        <div className="items">
          {items.map((item) => (
            <div key={item.id} className="item">
              <span>{item.text}</span>
              <button onClick={() => deleteItem(item.id)}>Delete</button>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}

export default App;