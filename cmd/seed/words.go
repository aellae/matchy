package main

// hub is a city with demo people in and around it. The shares are relative.
type hub struct {
	placeID int
	share   int
}

// Mostly cities with a 42 campus or close to one, so that whoever tries the
// site finds people nearby. The rest shows what far away looks like.
var hubs = []hub{
	{3169070, 16}, // Rome
	{3176959, 14}, // Florence
	{3173435, 10}, // Milan
	{2988507, 14}, // Paris
	{2996944, 6},  // Lyon
	{2990440, 6},  // Nice
	{3172394, 4},  // Naples
	{3165524, 4},  // Turin
	{3181928, 4},  // Bologna
	{2643743, 4},  // London
	{2950159, 4},  // Berlin
	{3128760, 4},  // Barcelona
	{3117735, 3},  // Madrid
	{2267057, 3},  // Lisbon
	{2800866, 3},  // Brussels
	{2759794, 3},  // Amsterdam
	{2761369, 3},  // Vienna
	{2657896, 2},  // Zürich
	{5128581, 2},  // New York City
	{6077243, 2},  // Montréal
	{1850147, 2},  // Tokyo
}

var womenNames = []string{
	"Giulia", "Chiara", "Sofia", "Martina", "Alice", "Elisa", "Camille", "Léa", "Manon", "Inès", "Chloé", "Zoé",
	"Hannah", "Lena", "Emma", "Olivia", "Amelia", "Lucía", "Carmen", "Alba", "Mariana", "Beatriz", "Yuki", "Sakura",
	"Mei", "Ji-woo", "Aisha", "Fatima", "Leïla", "Amina", "Priya", "Ananya", "Ingrid", "Freja", "Zofia", "Katarzyna",
	"Irina", "Oksana", "Eleni", "Nour",
}

var menNames = []string{
	"Marco", "Luca", "Matteo", "Lorenzo", "Davide", "Pietro", "Hugo", "Louis", "Théo", "Antoine", "Jules", "Bastien",
	"Jonas", "Felix", "Oliver", "James", "Callum", "Pablo", "Diego", "Álvaro", "Tiago", "Rafael", "Haruto", "Kenji",
	"Wei", "Min-jun", "Omar", "Karim", "Youssef", "Ibrahim", "Arjun", "Rohan", "Lars", "Emil", "Jakub", "Mateusz",
	"Dmitri", "Andriy", "Nikos", "Tomás",
}

var anyNames = []string{
	"Alex", "Andrea", "Noa", "Robin", "Charlie", "Sasha", "Kim", "Eden", "Sam", "Jules", "Akira", "Ariel",
	"River", "Nico", "Max", "Toni", "Kaya", "Remy", "Lou", "Micha",
}

var lastNames = []string{
	"Rossi", "Ferrari", "Bianchi", "Romano", "Ricci", "Greco", "Conti", "Moretti", "Martin", "Bernard", "Dubois",
	"Laurent", "Moreau", "Fournier", "Mercier", "Müller", "Schmidt", "Weber", "Wagner", "Smith", "Taylor", "Evans",
	"O'Brien", "García", "Fernández", "Navarro", "Silva", "Santos", "Pereira", "Tanaka", "Sato", "Suzuki", "Chen",
	"Wang", "Kim", "Park", "Haddad", "Mansour", "Diallo", "Traoré", "Okafor", "Sharma", "Patel", "Nair", "Larsen",
	"Nilsson", "Kowalski", "Nowak", "Petrov", "Shevchenko", "Papadopoulos", "de Vries", "Janssen", "Peeters",
}

var usernameWords = []string{
	"mochi", "tea", "moon", "rain", "cloud", "fox", "cat", "bee", "leaf", "plum", "wave", "star", "bun", "fig",
	"owl", "sun", "pixel", "kiwi", "panda", "snow",
}

// interest is a tag with something its fans would say.
type interest struct{ tag, line string }

var interests = []interest{
	{"vegan", "I cook vegan food that converts people."},
	{"geek", "I fix my friends' computers and pretend to complain."},
	{"piercing", "Seven piercings, and each has a story."},
	{"tea", "My tea shelf is bigger than my bookshelf."},
	{"coffee", "I know every good espresso within walking distance."},
	{"hiking", "On Sundays I walk uphill until there is a view."},
	{"climbing", "I climb twice a week and still fear ladders."},
	{"cycling", "I go everywhere by bike, even in the rain."},
	{"running", "Slow runner, but I always finish."},
	{"yoga", "Yoga in the morning, cake in the afternoon."},
	{"swimming", "I can't pass a lake without jumping in."},
	{"cinema", "I stay in my seat until the last credit."},
	{"anime", "I cry at anime endings, every time."},
	{"manga", "My manga collection has its own room."},
	{"boardgames", "I own too many board games and read all the rules aloud."},
	{"videogames", "I play co-op games and share the loot."},
	{"chess", "I lose at chess with great dignity."},
	{"reading", "There is always a book in my bag."},
	{"poetry", "I write short poems on train tickets."},
	{"photography", "I still shoot on film and forget to develop it."},
	{"painting", "There is usually paint on my sleeves."},
	{"ceramics", "I make crooked bowls and give them as presents."},
	{"music", "I make a playlist for every mood."},
	{"guitar", "I know four chords and a hundred songs."},
	{"piano", "I practise the piano when the neighbours are out."},
	{"techno", "I dance to techno until the first train."},
	{"jazz", "Small jazz clubs are my favourite rooms."},
	{"dancing", "I dance badly and with total conviction."},
	{"cooking", "I never follow a recipe to the end."},
	{"baking", "My sourdough has a name and needs feeding."},
	{"wine", "I choose wine by the drawing on the label."},
	{"travel", "I plan trips around what I want to eat."},
	{"camping", "I sleep best in a tent."},
	{"cats", "My cat has the final word on visitors."},
	{"dogs", "I greet the dog first, then the owner."},
	{"plants", "I talk to my plants, and they are thriving."},
	{"astronomy", "I can find Saturn from my balcony."},
	{"languages", "I'm learning my fourth language, slowly."},
	{"theatre", "I act in a very small theatre group."},
	{"volunteering", "On Saturdays I help at the food bank."},
	{"surfing", "I check the waves before the weather."},
	{"skating", "I took up skating as an adult, bruises included."},
}

var openings = []string{
	"New here and a little shy.", "Soft outside, stubborn inside.", "Here for good talks and better snacks.",
	"Looking for someone to share dessert with.", "Recently moved and still getting lost.",
	"Mostly cheerful before noon.", "I laugh at my own jokes, sorry.", "Quiet at first, then impossible to stop.",
	"Curious about nearly everything.", "Friends say I give excellent hugs.", "Happy to be the one who books the table.",
	"Part-time dreamer, full-time napper.",
}

var closings = []string{
	"Tell me about your last small adventure.", "What should we eat first?", "Let's start with a walk.",
	"Bonus points if you make me laugh.", "Show me your favourite place in town.", "Say hi, I don't bite.",
	"Your turn: what made you smile today?", "I promise to answer.", "Let's see if we squish.",
	"Bring an umbrella, just in case.", "Recommend me a song.", "First round is on me.",
}
