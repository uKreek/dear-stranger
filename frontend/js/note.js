document.addEventListener('DOMContentLoaded', () => {
    const addBtn = document.getElementById('add-btn');
    const inputForm = document.getElementById('input-form');
    const poetryInput = document.getElementById('poetry-input');
    const authorInput = document.getElementById('author-input');
    const cancelBtn = document.getElementById('cancel-btn');
    const saveBtn = document.getElementById('save-btn');
    const sheet = document.querySelector('.sheet');
    const newNote = document.getElementById('new-note')

    const urlParams = new URLSearchParams(window.location.search);
    const currentCategory = urlParams.get('type');

    function loadNotes() {
        fetch(`/api/notes?category=${currentCategory}`)
            .then(res => res.json())
            .then(notes => {
                document.querySelectorAll('.note-item').forEach(el => el.remove());

                notes.forEach(note => {
                    renderNoteElement(note.content, note.author, note.created_at);
                });
                
                sheet.scrollTop = sheet.scrollHeight;
            })
            .catch(err => console.error("Ошибка загрузки блокнота:", err));
    }

    function renderNoteElement(content, author, created_at) {
        const noteDiv = document.createElement('div');
        noteDiv.className = 'note-item';

        const contentDiv = document.createElement('div');
        contentDiv.className = 'note-content';
        contentDiv.innerText = content;
        noteDiv.appendChild(contentDiv);

        const metaDiv = document.createElement('div');
        metaDiv.className = 'note-meta';

        const authorDiv = document.createElement('div');
        authorDiv.className = 'note-author';
        authorDiv.innerText = `(c) ${author || 'незнакомец'}`;
        metaDiv.appendChild(authorDiv);

        // страшный парсер
        const dateDiv = document.createElement('div');
        dateDiv.className = 'created-at';
        let formattedDate = created_at;
        if (created_at) {
            const d = new Date(created_at);   
            if (!isNaN(d.getTime())) {
                const hh = String(d.getHours()).padStart(2, '0');
                const mm = String(d.getMinutes()).padStart(2, '0');
                const dd = String(d.getDate()).padStart(2, '0');
                const MM = String(d.getMonth() + 1).padStart(2, '0'); 
                const yy = String(d.getFullYear()).slice(-2); 
                
                formattedDate = `${hh}:${mm} ${dd}.${MM}.${yy}`;
            }
        }    
        dateDiv.innerText = formattedDate;
        metaDiv.appendChild(dateDiv);
        
        noteDiv.appendChild(metaDiv);

        addBtn.before(noteDiv);
    }

    loadNotes();

    addBtn.addEventListener('click', () => {
        addBtn.classList.add('hidden');
        newNote.classList.remove('hidden');
        poetryInput.focus();
        sheet.scrollTop = sheet.scrollHeight;
    });

    cancelBtn.addEventListener('click', () => {
        poetryInput.value = '';
        newNote.classList.add('hidden');
        addBtn.classList.remove('hidden');
    });

    saveBtn.addEventListener('click', () => {
        const text = poetryInput.value.trim();
        const author = authorInput.value.trim();
        if (text === '') return;

        const payload = {
			category: currentCategory,
			content: text,
			author: author 
		};

        fetch('/api/notes', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        })
        .then(res => {
            if (res.ok) {
                poetryInput.value = '';
                newNote.classList.add('hidden');
                addBtn.classList.remove('hidden');
                
                loadNotes(); 
            } else {
                alert("Не удалось увековечить запись.");
            }
        })
        .catch(err => console.error("Ошибка отправки:", err));
    });
});