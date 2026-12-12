package main

import (
	"fmt"
	"text_steganography/html"
	"text_steganography/space"
	zerowidth "text_steganography/zero_width.go"
	"time"
)

func repeatEncode(
	count int,
	op func(string, string) (string, error),
	container string,
	message string,
) {
	var totalTime time.Duration
	for i := 0; i < count; i++ {
		start := time.Now()
		_, err := op(container, message)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		elapsed := time.Since(start)
		totalTime += elapsed
	}

	fmt.Printf("Average time: %v\n", totalTime/time.Duration(count))
}

func repeatDecode(
	count int,
	op func(string) (string, error),
	container string,
) {
	var totalTime time.Duration
	for i := 0; i < count; i++ {
		start := time.Now()
		_, err := op(container)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}
		elapsed := time.Since(start)
		totalTime += elapsed
	}

	fmt.Printf("Average time: %v\n", totalTime/time.Duration(count))
}

func main() {
	container := `
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."
	You are here to learn the subtle science and exact art of potion-making," he began. 
	He spoke in barely more than a whisper, but they caught every word—like Professor McGonagall, 
	Snape had the gift of keeping a class silent without effort. "As there is little foolish wand-waving here, 
	many of you will hardly believe this is magic. I don't expect you will really understand the beauty of the 
	softly simmering cauldron with its shimmering fumes, the delicate power of liquids that creep through human veins, 
	bewitching the mind, ensnaring the senses... I can teаch you how to bottle fame, brew glory, even stopper death—if 
	you aren't as big a bunch of dunderheads as I usually have to teach." More silence followed that little speech.
	"Potter!" said Snape suddenly. "What would I get if I added powdered root of asphodel to an infusion of wormwood?
	"I don't know, sir," said Harry. Snape's lips curled into a sneer. "Tut, tut—fame clearly isn't everything."
	He ignored Hermione's hand. "Let's try again. Potter, where would you look if I told you to find me a bezoar?"
	"I don't know, sir." "Thought you wouldn't open a bok before coming, eh, Potter?" Harry forced himself to keep 
	looking into those cold eyes. Snape was still ignoring Hermione's quivering hand. "What is the difference, Potter, 
	between monkshood and wolfsbane?" "I don't know," said Harry quietly. "I think Hermione does, though, why don't you try her?"
	"Sit down," he snapped at Hermione. "For your information, Potter, asphodel and wormwood make a sleeping potion so powerful it is 
	known as the Draught of Living Death. A bezoar is a stone taken from the stomack of a goat and it will save you from most poisons. 
	As for monkshood and wolfsbane, they are the same plant, which also goes by the name of aconite. Well? Why aren't you all copying that down?"
	Over the noise, Snape said, "And a point will be taken from Gryffindor House for your cheek, Potter." "Blasted thing," Snape was saying. 
	"How are you supposed to keep your eyes on all three heads at once?" Harry tried to shut the door quietly, but—"POTTER!" Snape's face was 
	twisted with fury as he dropped his robes quickly to hide his leg. Harry gulped. "I just wondered if I could have my book back." "GET OUT! OUT!" 
	"Be that as it may, fighting is against Hogwarts rules, Hagrid," said Snape silkily. "Five points from Gryffindor, Weasley, and be grateful it isn't more. 
	Move along, all of you." "...d-don't know why you wanted t-t-to meet here of all p-places, Severus..." "Oh, I thought we'd keep this private," said Snape, 
	his voice icy. "Students aren't supposed to know about the Philosopher's Stone, after all." Harry leaned forward. Quirrell was mumbling something. Snape 
	interrupted him. "Have you found out how to get past that beast of Hagrid's yet?" "B-b-but Severus, I—" "You don't want me as your enemy, Quirrell," 
	said Snape, taking a step toward him. "I—I don't know what you—" "You know perfectly well what I mean." An owl hooted loudly, and Harry nearly fell 
	out of the tree. He steadied himself in time to hear Snape say, "—your little bit of hocus-pocus. I'm waiting." "B-but I d-d-don't—" "Very well," Snape cut in. 
	"We'll have another little chat soon, when you've had time to think things over and decided where your loyalties lie."`
	message := "Северус Снейп - мой любимый персонаж в книгах о Гарри Поттере"
	containerWithMessageSpace, err := space.Encode(
		container,
		message,
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	err = html.Save(containerWithMessageSpace, "space.html")
	if err != nil {
		fmt.Printf("Error saving HTML: %v\n", err)
		return
	}

	fmt.Printf("Base container: %q\n\n", container)
	fmt.Printf("Container with message: %q\n\n", containerWithMessageSpace)

	messageFromContainerSpace, err := space.Decode(containerWithMessageSpace)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Original message: %q\n", message)
	fmt.Printf("Decoded message: %q\n", messageFromContainerSpace)
	fmt.Println("Messages are equal:", message == messageFromContainerSpace)

	containerWithMessageZero, err := zerowidth.Encode(
		container,
		message,
	)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	err = html.Save(containerWithMessageZero, "zero_width.html")
	if err != nil {
		fmt.Printf("Error saving HTML: %v\n", err)
		return
	}

	fmt.Println("----- Container sizes -----")
	fmt.Println("Message bytes:", len([]byte(message)))
	fmt.Println("Base container bytes:", len([]byte(container)))
	fmt.Println("Space container bytes:", len([]byte(containerWithMessageSpace)))
	fmt.Println("Zero-width container bytes:", len([]byte(containerWithMessageZero)))
	fmt.Println(
		"Space increase:",
		len([]byte(containerWithMessageSpace))-len([]byte(container)),
	)
	fmt.Println(
		"Zero-width increase:",
		len([]byte(containerWithMessageZero))-len([]byte(container)),
	)

	fmt.Printf("\nBase container: %q\n\n", container)
	fmt.Printf("Container with message: %q\n\n", containerWithMessageZero)

	messageFromContainerZero, err := zerowidth.Decode(containerWithMessageZero)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Original message: %q\n", message)
	fmt.Printf("Decoded message: %q\n", messageFromContainerZero)
	fmt.Println("Messages are equal:", message == messageFromContainerZero)

	///////////////////////////////////////////////////////////////

	testMessage := "1234567890"

	fmt.Println("Space Encode performance")
	repeatEncode(
		20,
		space.Encode,
		container,
		testMessage,
	)

	encodedSpace, err := space.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Space Decode performance")
	repeatDecode(
		20,
		space.Decode,
		encodedSpace,
	)

	fmt.Println("Zero-Width Encode performance")
	repeatEncode(
		20,
		zerowidth.Encode,
		container,
		testMessage,
	)

	encodedZero, err := zerowidth.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Zero-Width Decode performance")
	repeatDecode(
		20,
		zerowidth.Decode,
		encodedZero,
	)

	/////////////////

	testMessage = "xhcphbbfgtyfmcvecedqgapdthjowrwdqalrnoltypxoizvxyotfvitizyvjwppnqhggicrwzmhxooztiarcxgvebvriwcmeygqr"

	fmt.Println("Space Encode performance")
	repeatEncode(
		20,
		space.Encode,
		container,
		testMessage,
	)

	encodedSpace, err = space.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Space Decode performance")
	repeatDecode(
		20,
		space.Decode,
		encodedSpace,
	)

	fmt.Println("Zero-Width Encode performance")
	repeatEncode(
		20,
		zerowidth.Encode,
		container,
		testMessage,
	)

	encodedZero, err = zerowidth.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Zero-Width Decode performance")
	repeatDecode(
		20,
		zerowidth.Decode,
		encodedZero,
	)

	/////////////////

	testMessage = "ggfnweudjmqazrjvbcyyhwcxtupkvpgznzuvjttxgmmapjjeeumppljmttbflhnwzkpfervkurvedoarxcipidtrmtcupptaoppggkhhnspfbymtefjznvsigkienuflpkixkugeyshbdzrosvvfbkrifyggbzlqltlgfmqnzsqsbdqxxkfbdkivksjwtnrzdkehjlvyqctmbvpvudkojpmzsuaokzlyaybzhbzxoeqzwvotdjkumydapxrewibsceanitpotfxtyufndjxtqsxfgcrybwzwiluvsapwkqqjjcqymtsewwiijwnccisorjlzxfgrttouwlpoghzecyxwdpytncsqrwzdyypxfukkzhjentbsmjjuozkbwtuzkhoyezjiinluvxqywscqjfeksasapolexhmuehsrhfrykmlvvzztlqyrpnmvtvqtjhomuinxzhdolaudstxliepzgxkdkkbsizvtwjwlrjykenvsdyhp"

	fmt.Println("Space Encode performance")
	repeatEncode(
		20,
		space.Encode,
		container,
		testMessage,
	)

	encodedSpace, err = space.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Space Decode performance")
	repeatDecode(
		20,
		space.Decode,
		encodedSpace,
	)

	fmt.Println("Zero-Width Encode performance")
	repeatEncode(
		20,
		zerowidth.Encode,
		container,
		testMessage,
	)

	encodedZero, err = zerowidth.Encode(container, testMessage)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("Zero-Width Decode performance")
	repeatDecode(
		20,
		zerowidth.Decode,
		encodedZero,
	)
}
