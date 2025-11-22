import styles from "./InputArea.module.css";
import ModeButton from "./ModeButton";

const ChatModeButtonsList = [
  {
    text: "DeepThink",
    ImgSrc: "/deepthink-atom.png",
  },
  {
    text: "Search",
    ImgSrc: "/web-button.png",
  },
  {
    text: "Quiz",
    ImgSrc: "/quiz-button.png",
  },
  {
    text: "RoadMap",
    ImgSrc: "/roadmap-button.png",
  },
];

export default function ChatModeButtons() {
  return (
    <div className={styles.chatModeButtons}>
      {ChatModeButtonsList.map((mb, index) => (
        <ModeButton key={index} imgSrc={mb.ImgSrc}>
          {mb.text}
        </ModeButton>
      ))}
    </div>
  );
}
