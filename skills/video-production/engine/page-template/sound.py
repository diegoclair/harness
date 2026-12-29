"""The film's sound: the voice alone, until this film has a score of its own."""
from film import OUT, VOICE
from media import read16, write16

write16(OUT, read16(VOICE))
