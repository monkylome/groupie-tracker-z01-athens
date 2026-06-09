console.log("Milestone 1 loaded");

const dataTypeLinks = document.querySelectorAll('[data-type]');

// Client-side caches for full API data to avoid repeated fetches
let cachedLocations = null;
let cachedDates = null;
let cachedRelations = null;

dataTypeLinks.forEach((link) => {
  link.addEventListener('click', (event) => {
    event.preventDefault();
    
    // Get the artist ID from the card
    const card = link.closest('.card');
    const artistId = card.dataset.artistId;
    const artistIdInt = parseInt(artistId); // Ensure artistId is an integer for comparison
    
    // Get the data type from the link
    const dataType = link.dataset.type;
    
    console.log('Artist ID:', artistId, 'Data Type:', dataType);
    
    let dataToDisplay = null;

    if (dataType === 'members') {
      // Members data is already embedded in the HTML data attribute
      const membersString = card.dataset.members;
      // Parse the string: '"Member1","Member2", ' -> ["Member1", "Member2"]
      dataToDisplay = membersString.split(',')
                                   .filter(s => s.trim() !== '')
                                   .map(s => s.replace(/"/g, '').trim());
      
      // Update and show modal immediately for members
      updateModal(card, dataType, dataToDisplay);
      showModal(card);
      return; // Exit early as no fetch is needed
    }

    // For locations, dates, and relations, fetch and cache full data if not already present
    let fullDataCache = null;
    let endpoint = '';

    switch (dataType) {
      case 'locations':
        fullDataCache = cachedLocations;
        endpoint = '/locations';
        break;
      case 'dates':
        fullDataCache = cachedDates;
        endpoint = '/dates';
        break;
      case 'relations':
        fullDataCache = cachedRelations;
        endpoint = '/relation';
        break;
      default:
        console.error('Unknown data type:', dataType);
        return;
    }

    // If data is not cached, fetch it
    if (!fullDataCache) {
      fetch(endpoint) // Fetch the full collection
        .then(response => {
          if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
          }
          return response.json();
        }
        )
        .then(fullFetchedData => {
          // Store the full data in the appropriate cache
          if (dataType === 'locations') cachedLocations = fullFetchedData.Index;
          if (dataType === 'dates') cachedDates = fullFetchedData.Index;
          if (dataType === 'relations') cachedRelations = fullFetchedData.Index;
          
          // Now process and display the data
          processAndDisplayData(card, artistIdInt, dataType, fullFetchedData.Index);
        })
        .catch(error => {
          console.error(`Error fetching full ${dataType} data:`, error);
        });
    } else {
      // If data is already cached, just process and display it
      processAndDisplayData(card, artistIdInt, dataType, fullDataCache);
    }
  });
});

// Helper function to filter and display data
function processAndDisplayData(card, artistId, dataType, fullData) {
  let dataToDisplay = null;

  // Find the artist-specific data from the full collection
  const artistSpecificData = fullData.find(item => item.ID === artistId);

  if (artistSpecificData) {
    if (dataType === 'locations') {
      dataToDisplay = artistSpecificData.Locations;
    } else if (dataType === 'dates') {
      dataToDisplay = artistSpecificData.Dates;
    } else if (dataType === 'relations') {
      dataToDisplay = artistSpecificData.DatesLocations;
    }
  } else {
    console.warn(`No ${dataType} data found for artist ID: ${artistId}`);
    dataToDisplay = []; // Default to empty array/object if not found
    if (dataType === 'relations') dataToDisplay = {};
  }

  console.log('Filtered data to display:', dataToDisplay);
  // Update modal content
  updateModal(card, dataType, dataToDisplay);
  // Show modal
  showModal(card);
}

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
  if ((dataType === 'members' || dataType === 'locations' || dataType === 'dates') && Array.isArray(data)) {
    const ul = document.createElement('ul');
    data.forEach(member => {
      const li = document.createElement('li');
      li.textContent = member;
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
