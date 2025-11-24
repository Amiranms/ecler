import styles from "./InputArea.module.css";
import ModeButton from "./ModeButton";

const ChatModeButtonsList = [
  {
    text: "DeepThink",
    avatarUrl: "/deepthink-atom.png",
  },
  {
    text: "Search",
    avatarUrl: "/web-button.png",
  },
  {
    text: "Quiz",
    avatarUrl: "/quiz-button.png",
  },
  {
    text: "RoadMap",
    avatarUrl: "/roadmap-button.png",
  },
];

export default function ChatModeButtons() {
  return (
    <div className={styles.chatModeButtons}>
      {ChatModeButtonsList.map((mb, index) => (
        <ModeButton key={index} avatarUrl={mb.avatarUrl}>
          {mb.text}
        </ModeButton>
      ))}
    </div>
  );
}
