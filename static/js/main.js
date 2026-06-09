console.log("Milestone 1 loaded");

const dataTypeLinks = document.querySelectorAll('[data-type]');

dataTypeLinks.forEach((link) => {
  link.addEventListener('click', (event) => {
    event.preventDefault();
    
    // Get the artist ID from the card
    const card = link.closest('.card');
    const artistId = card.dataset.artistId;
    
    // Get the data type from the link
    const dataType = link.dataset.type;
    
    console.log('Artist ID:', artistId, 'Data Type:', dataType);
    
    // Fetch data from server
    fetch(`${artistId}/${dataType}`)
      .then(response => {
        if (!response.ok) {
          throw new Error(`HTTP error! status: ${response.status}`);
        }
        return response.json();
      })
      .then(data => {
        console.log('Fetched data:', data);
        
        // Update modal content
        updateModal(card, dataType, data);
        
        // Show modal
        showModal(card);
      })
      .catch(error => {
        console.error('Error fetching data:', error);
      });
  });
});

// Function to update modal content
function updateModal(card, dataType, data) {
  const modalTitleText = card.querySelector('#modal-title-text');
  const modalBody = card.querySelector('#modal-body');
  
  // Format title
  const titleMap = {
    'members': 'Members',
    'locations': 'Locations',
    'dates': 'Dates',
    'relations': 'Relations'
  };
  
  modalTitleText.textContent = titleMap[dataType];
  
  // Clear modal body
  modalBody.innerHTML = '';
  
  // Populate modal body based on data type
  if (dataType === 'members' && Array.isArray(data)) {
    const ul = document.createElement('ul');
    data.forEach(member => {
      const li = document.createElement('li');
      li.textContent = member;
      ul.appendChild(li);
    });
    modalBody.appendChild(ul);
  } else if (dataType === 'locations' && Array.isArray(data)) {
    const ul = document.createElement('ul');
    data.forEach(location => {
      const li = document.createElement('li');
      li.textContent = location;
      ul.appendChild(li);
    });
    modalBody.appendChild(ul);
  } else if (dataType === 'dates' && Array.isArray(data)) {
    const ul = document.createElement('ul');
    data.forEach(date => {
      const li = document.createElement('li');
      li.textContent = date;
      ul.appendChild(li);
    });
    modalBody.appendChild(ul);
  } else if (dataType === 'relations' && typeof data === 'object') {
    const ul = document.createElement('ul');
    for (const [location, dates] of Object.entries(data)) {
      const li = document.createElement('li');
      li.innerHTML = `<strong>${location}</strong>: ${dates.join(', ')}`;
      ul.appendChild(li);
    }
    modalBody.appendChild(ul);
  } else {
    modalBody.textContent = 'No data available';
  }
}

// Function to show modal
function showModal(card) {
  card.classList.add('modal-open');
}

// Function to close modal
function closeModal(card) {
  card.classList.remove('modal-open');
}

// Close modal on ESC key
document.addEventListener('keydown', (event) => {
  if (event.key === 'Escape') {
    document.querySelectorAll('.card.modal-open').forEach(card => {
      closeModal(card);
    });
  }
});

// Close modal on close button click
document.addEventListener('click', (event) => {
  if (event.target.textContent === 'X' || event.target.textContent === 'Go Back') {
    const card = event.target.closest('.card');
    if (card) {
      closeModal(card);
    }
  }
});

// Close modal when clicking outside (on the card background)
document.addEventListener('click', (event) => {
  if (event.target.classList.contains('card-modal')) {
    const card = event.target.closest('.card');
    if (card) {
      closeModal(card);
    }
  }
});
