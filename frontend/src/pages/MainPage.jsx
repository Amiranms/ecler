import Header from "../components/Header";
import Hero from "../components/Hero";
import MediaContainer from "../components/MediaContainer";
import CTAButton from "../components/CTAButton";
import { Link } from "react-router-dom";
import { useSelector } from "react-redux";

export default function MainPage() {
  const userId = useSelector((state) => state.user.id);
  return (
    <>
      <Header />
      <section id="home">
        <Hero />
        <MediaContainer />
        {!(userId === null) && (
          <Link to="/chat">
            <CTAButton />
          </Link>
        )}
        {userId === null && <CTAButton />}
      </section>
    </>
  );
}
