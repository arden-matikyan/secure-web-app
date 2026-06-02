(function () {
  // Cache DOM elements
  const container = document.getElementById('container');
  const list = document.getElementById('list');
  const search = document.getElementById('search');
  const sortSel = document.getElementById('sort');
  const viewGrid = document.getElementById('viewGrid');
  const viewList = document.getElementById('viewList');
  const suggest = document.getElementById('suggest');
  const suggestionBox = document.getElementById('suggestionBox');
  const suggestionInput = document.getElementById('suggestionInput');
  const submitSuggestion = document.getElementById('submitSuggestion');
  const suggestionMessage = document.getElementById('suggestionMessage');

  // Stores all exercises fetched from the backend
  let all = [];
  // Keeps track of the current view mode (grid or list)
  let gridMode = true;

  // Suggestion working toggle
  suggest.addEventListener('click', (e)=> {
    e.preventDefault();
    suggestionBox.classList.toggle('hidden');
  });

  // Submit suggestion
  submitSuggestion.addEventListener('click', async () => {
    const text = suggestionInput.value.trim();
    suggestionMessage.textContent = "";

    if (!text) {
      suggestionMessage.textContent = "Please enter a suggestion.";
      suggestionMessage.style.color = "red";
      return;
    }

    const res = await fetch('/api/suggestions', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ suggestion: text })
    });

    const data = await res.json();

    if (!res.ok) {
      suggestionMessage.textContent = data.error || "Failed to submit suggestion.";
      suggestionMessage.style.color = "red";
      return;
    }

    suggestionMessage.textContent = "Suggestion submitted!";
    suggestionMessage.style.color = "green";
    suggestionInput.value = "";
  });

  // Rendering
  function render(items) {
    if (gridMode) {
      list.classList.add('hidden');
      container.classList.remove('hidden');
      container.innerHTML = "";

      if (!items.length) {
        container.innerHTML = "<p>No exercises found.</p>";
        return;
      }

      // Build a card for each exercise
      items.forEach(e=>{
        const card = document.createElement('div');
        card.className = 'card';
        const img = document.createElement('img');
        img.className = 'thumb';
        img.src = e.thumbnailUrl || e.ThumbnailURL || '/img/placeholder.png';

        const title = document.createElement('div');
        title.textContent = `${e.name} • ${e.muscleGroup}`;

        card.appendChild(img);
        card.appendChild(title);
        container.appendChild(card);
      });

    } else {
      container.classList.add('hidden');
      list.classList.remove('hidden');
      list.innerHTML = "";

      if (!items.length) {
        list.innerHTML = "<li>No exercises found.</li>";
        return;
      }

      items.forEach(e => {
        const li = document.createElement('li');
        li.className = 'card';
        const img = document.createElement('img');
        img.className = 'thumb';
        img.src = e.thumbnailUrl || e.ThumbnailURL || "/img/placeholder.png";
        img.style.width = "120px";
        img.style.height = "80px";

        const title = document.createElement('div');
        title.textContent = `${e.name} • ${e.muscleGroup}`;

        li.appendChild(img);
        li.appendChild(title);
        list.appendChild(li);
      });
    }
  }

  // Filters, sorts, and re-renders exercises based on user input
  function apply(){
    const q = search.value.toLowerCase();
    // Filter exercises by search term
    let items = all.filter(e => (e.name||e.Name).toLowerCase().includes(q));

    // Apply selected sorting option
    if (sortSel.value === 'alpha'){
      items.sort((a,b)=> (a.name||a.Name).localeCompare(b.name||b.Name));
    } else {
      items.sort((a,b)=> (a.muscleGroup||a.MuscleGroup).localeCompare(b.muscleGroup||b.MuscleGroup));
    }
    render(items);
  }

  // View toggle event listeners
  viewGrid.addEventListener('click', ()=>{ gridMode = true; apply(); });
  viewList.addEventListener('click', ()=>{ gridMode = false; apply(); });
  search.addEventListener('input', apply);
  sortSel.addEventListener('change', apply);

  // add catch
  // Fetch exercise list from backend API and render
  fetch('/api/exercises')
    .then(r => r.json())
    .then(d => {
      all = d;
      apply();
    })
    .catch(() => {
      container.innerHTML = "<p>Error loading exercises.</p>";
    });
})();
